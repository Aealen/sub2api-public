/**
 * 指纹检测（模型指纹自助检测，集成 github.com/Ikaleio/lm-detector）
 *
 * 链路：本文件负责面板侧的挑战下发 / 指纹分析 / 数据版本三个面板接口；
 * 模型调用由页面持用户自己的密钥直调网关 /v1/chat/completions（同域、
 * 照常计费），拿齐回复后再提交 analyze。
 */

import { apiClient, buildGatewayUrl } from './client'

// ---------- 面板接口 ----------

export interface FingerprintChallenge {
  id: string
  expected_count: number
  prompt: string
}

export interface FingerprintOutput {
  text: string
  expected_count: number
}

export interface FingerprintRankResult {
  model: string
  display_name: string
  family: string
  family_name: string
  score: number
  probability: number | null
}

export interface FingerprintDiagnostic {
  index: number
  parsed_numbers: number
  minimum_numbers: number
  accepted: boolean
  raw_out_of_range_count: number
}

/** 分析结果（后端透传 lmfpd.Analysis，全字段恒存在） */
export interface FingerprintAnalysis {
  decision: 'scored' | 'partial' | 'unscorable' | 'not_model' | string
  prediction: string
  prediction_name: string
  family_prediction: string
  family_prediction_name: string
  results: FingerprintRankResult[]
  ranking_score: number | null
  /** 封闭集概率：仅 scored 且校准匹配时有值，全部候选合计 100% */
  probability: number | null
  probability_status: 'reference_calibrated' | 'unavailable' | string
  used_outputs: number
  diagnostics: FingerprintDiagnostic[]
  method: string
  evidence: {
    insufficient: boolean
    label: string
    reason: string
    threshold: number | null
    method: string
  }
}

export interface FingerprintInfo {
  built_at: string
  /** 画图检测提示词（管理员后台可编辑，实时读库） */
  drawing_prompt?: string
  /** 提示词版本号；0 表示使用内置兜底文案 */
  drawing_prompt_version?: number
}

/** 生成挑战；count 省略时为一轮条数（3），换题场景可单取 1 条 */
export async function getChallenges(count?: number): Promise<FingerprintChallenge[]> {
  const { data } = await apiClient.get<FingerprintChallenge[]>('/fingerprint/challenges', {
    params: count ? { count } : undefined
  })
  return data
}

/** 检测记录条目（后端保存的分析快照） */
export interface FingerprintRecord {
  id: number
  /** 检测类型：fingerprint（指纹检测）| drawing（画图检测） */
  kind: string
  api_key_name: string
  model: string
  prediction: string
  prediction_name: string
  family_prediction: string
  decision: string
  probability: number | null
  used_outputs: number
  total_outputs: number
  created_at: string
  /** 检测人脱敏邮箱（仅全站概览返回） */
  user_email_masked?: string
  /** 指纹检测为完整分析结果；画图检测为 { html, prompt } 快照 */
  result?: FingerprintAnalysis & { html?: string; prompt?: string; error?: string }
}

export async function analyze(
  model: string,
  outputs: FingerprintOutput[],
  apiKey?: { id: number; name: string },
  prompts?: string[]
): Promise<FingerprintAnalysis> {
  const { data } = await apiClient.post<FingerprintAnalysis>('/fingerprint/analyze', {
    model,
    api_key_id: apiKey?.id ?? 0,
    api_key_name: apiKey?.name ?? '',
    prompts: prompts ?? [],
    outputs
  })
  return data
}

export async function getInfo(): Promise<FingerprintInfo> {
  const { data } = await apiClient.get<FingerprintInfo>('/fingerprint/info')
  return data
}

export async function getRecords(limit = 20): Promise<FingerprintRecord[]> {
  const { data } = await apiClient.get<FingerprintRecord[]>('/fingerprint/records', {
    params: { limit }
  })
  return data
}

/** 全站记录按分组聚合的条目 */
export interface FingerprintOverviewGroup {
  group_id: number
  group_name: string
  records: FingerprintRecord[]
}

/** 保存一次画图检测记录（成功或失败均可；失败时传 error） */
export async function saveDrawingRecord(payload: {
  model: string
  api_key_id: number
  api_key_name: string
  prompt: string
  output: string
  error?: string
}): Promise<void> {
  await apiClient.post('/fingerprint/drawing-record', payload)
}

/** 全站检测记录（按分组聚合，供健康度概览；不含密钥名称） */
export async function getOverview(limit = 120): Promise<FingerprintOverviewGroup[]> {
  const { data } = await apiClient.get<FingerprintOverviewGroup[]>('/fingerprint/overview', {
    params: { limit }
  })
  return data
}

export const fingerprintAPI = { getChallenges, analyze, getInfo, getRecords, getOverview, saveDrawingRecord }

// ---------- 网关直调（用户密钥，照 batchImage.ts 模式） ----------

export interface GatewayModel {
  id: string
  object?: string
}

export interface GatewayModelsResponse {
  object?: string
  data: GatewayModel[]
}

interface ChatCompletionResponse {
  choices?: Array<{
    message?: {
      content?: string | null
      reasoning_content?: string | null
    }
  }>
  error?: { message?: string; code?: string | number }
  message?: string
}

async function parseGatewayError(response: Response): Promise<Error> {
  try {
    const body = await response.json()
    const message = body?.error?.message || body?.message || response.statusText
    const error = new Error(message)
    ;(error as any).status = response.status
    return error
  } catch {
    const error = new Error(response.statusText || `HTTP ${response.status}`)
    ;(error as any).status = response.status
    return error
  }
}

/** 拉取该密钥可用的模型列表（网关视角的真实可用口径） */
export async function listGatewayModels(apiKey: string): Promise<string[]> {
  const response = await fetch(buildGatewayUrl('/v1/models'), {
    headers: { Authorization: `Bearer ${apiKey}` }
  })
  if (!response.ok) throw await parseGatewayError(response)
  const body = (await response.json()) as GatewayModelsResponse
  return (body?.data || []).map((m) => m.id).sort((a, b) => a.localeCompare(b))
}

/**
 * 调一次模型拿一条回复。
 *
 * max_tokens 给大（32000）：部分上游强制思考且无法关闭，reasoning 可能吃掉
 * 数千至上万 token，小值会导致正文被截断、有效数字不足。非流式 JSON，超时
 * 由调用方 AbortSignal 控制。
 */
export async function callChatCompletion(
  apiKey: string,
  model: string,
  prompt: string,
  signal?: AbortSignal,
  maxTokens = 32000
): Promise<string> {
  const response = await fetch(buildGatewayUrl('/v1/chat/completions'), {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${apiKey}`,
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      model,
      messages: [{ role: 'user', content: prompt }],
      max_tokens: maxTokens,
      stream: false
    }),
    signal
  })
  if (!response.ok) throw await parseGatewayError(response)
  const body = (await response.json()) as ChatCompletionResponse
  return body?.choices?.[0]?.message?.content ?? ''
}

/** 流式调用的统计结果 */
export interface StreamResult {
  text: string
  /** 首 token 延迟（毫秒），非流式兜底时为总耗时 */
  ttftMs: number | null
  /** 总耗时（毫秒） */
  latencyMs: number
}

/**
 * 流式调用一次模型（SSE），实时把累计文本回调给调用方。
 *
 * 用于指纹检测样本：生成过程中即可看到数字逐段出现。上游若忽略 stream
 * 返回普通 JSON（部分转售站），自动兜底按整体响应处理。reasoning_content
 * 与 content 分离时只取 content（思考过程不计入）。
 */
export async function callChatCompletionStream(
  apiKey: string,
  model: string,
  prompt: string,
  signal: AbortSignal | undefined,
  maxTokens: number,
  onProgress: (accumulated: string) => void
): Promise<StreamResult> {
  const startedAt = performance.now()
  let firstTokenAt: number | null = null
  const response = await fetch(buildGatewayUrl('/v1/chat/completions'), {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${apiKey}`,
      'Content-Type': 'application/json',
      Accept: 'text/event-stream'
    },
    body: JSON.stringify({
      model,
      messages: [{ role: 'user', content: prompt }],
      max_tokens: maxTokens,
      stream: true
    }),
    signal
  })
  if (!response.ok) throw await parseGatewayError(response)

  const contentType = response.headers.get('content-type') || ''
  // 上游忽略 stream 返回整段 JSON 时兜底
  if (!response.body || contentType.includes('application/json')) {
    const body = (await response.json()) as ChatCompletionResponse
    const text = body?.choices?.[0]?.message?.content ?? ''
    onProgress(text)
    const latency = performance.now() - startedAt
    return { text, ttftMs: latency, latencyMs: latency }
  }

  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  let accumulated = ''
  for (;;) {
    const { done, value } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    // 按行处理 SSE：data: {...} / data: [DONE]
    let newlineIdx: number
    while ((newlineIdx = buffer.indexOf('\n')) >= 0) {
      const line = buffer.slice(0, newlineIdx).trim()
      buffer = buffer.slice(newlineIdx + 1)
      if (!line.startsWith('data:')) continue
      const payload = line.slice(5).trim()
      if (!payload || payload === '[DONE]') continue
      let chunk: { choices?: Array<{ delta?: { content?: string | null } }>; error?: { message?: string } }
      try {
        chunk = JSON.parse(payload)
      } catch {
        continue // 心跳/非 JSON 帧跳过
      }
      if (chunk.error?.message) throw new Error(chunk.error.message)
      const content = chunk.choices?.[0]?.delta?.content
      if (typeof content === 'string' && content) {
        if (firstTokenAt === null) firstTokenAt = performance.now()
        accumulated += content
        onProgress(accumulated)
      }
    }
  }
  return {
    text: accumulated,
    ttftMs: firstTokenAt !== null ? firstTokenAt - startedAt : null,
    latencyMs: performance.now() - startedAt
  }
}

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
  /** 指纹检测为完整分析结果；画图检测为 { html, prompt } 快照 */
  result?: FingerprintAnalysis & { html?: string; prompt?: string }
}

export async function analyze(
  model: string,
  outputs: FingerprintOutput[],
  apiKey?: { id: number; name: string }
): Promise<FingerprintAnalysis> {
  const { data } = await apiClient.post<FingerprintAnalysis>('/fingerprint/analyze', {
    model,
    api_key_id: apiKey?.id ?? 0,
    api_key_name: apiKey?.name ?? '',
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

/** 保存一次画图检测记录（生成成功后调用） */
export async function saveDrawingRecord(payload: {
  model: string
  api_key_id: number
  api_key_name: string
  prompt: string
  output: string
}): Promise<void> {
  await apiClient.post('/fingerprint/drawing-record', payload)
}

export const fingerprintAPI = { getChallenges, analyze, getInfo, getRecords, saveDrawingRecord }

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

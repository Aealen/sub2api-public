import { apiClient } from '../client'

/** 一条提示词模板版本记录 */
export interface FingerprintPromptVersion {
  id: number
  kind: string
  name: string
  content: string
  version: number
  active: boolean
  created_by: number
  created_at: string
  updated_at: string
}

/** 版本列表 + 当前启用内容 */
export interface FingerprintPromptListResponse {
  kind: string
  versions: FingerprintPromptVersion[]
  active_content: string
  active_version: number
  default_content: string
}

export interface CreateFingerprintPromptPayload {
  kind?: string
  name?: string
  content: string
}

/** 列出指定用途的全部提示词版本 */
export async function listFingerprintPrompts(kind = 'drawing'): Promise<FingerprintPromptListResponse> {
  const { data } = await apiClient.get<FingerprintPromptListResponse>('/admin/settings/fingerprint/prompts', {
    params: { kind }
  })
  return data
}

/** 保存新版本并立即启用 */
export async function createFingerprintPrompt(
  payload: CreateFingerprintPromptPayload
): Promise<FingerprintPromptVersion> {
  const { data } = await apiClient.post<FingerprintPromptVersion>(
    '/admin/settings/fingerprint/prompts',
    { kind: 'drawing', ...payload }
  )
  return data
}

/** 启用指定历史版本（回滚） */
export async function activateFingerprintPrompt(id: number): Promise<FingerprintPromptVersion> {
  const { data } = await apiClient.post<FingerprintPromptVersion>(
    `/admin/settings/fingerprint/prompts/${id}/activate`
  )
  return data
}

export const fingerprintPromptAPI = {
  listFingerprintPrompts,
  createFingerprintPrompt,
  activateFingerprintPrompt
}

export default fingerprintPromptAPI

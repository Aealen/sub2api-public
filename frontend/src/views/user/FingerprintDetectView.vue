<template>
  <AppLayout>
    <div class="mx-auto w-full max-w-5xl space-y-6 px-4 py-6">
      <!-- 页头 -->
      <div>
        <h1 class="page-title">{{ t('fingerprint.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          {{ t('fingerprint.description') }}
        </p>
      </div>

      <!-- 配置区 -->
      <div class="card p-5">
        <div class="grid gap-4 sm:grid-cols-2">
          <div class="space-y-1.5">
            <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t('fingerprint.selectKey') }}
            </label>
            <Select
              v-model="selectedKeyId"
              :options="keyOptions"
              :placeholder="t('fingerprint.selectKeyPlaceholder')"
              :disabled="phase !== 'idle'"
              value-key="value"
              label-key="label"
              @update:model-value="onKeyChange"
            />
          </div>
          <div class="space-y-1.5">
            <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t('fingerprint.selectModel') }}
            </label>
            <Select
              v-model="selectedModel"
              :options="modelOptions"
              :placeholder="modelsLoading ? t('fingerprint.loadingModels') : t('fingerprint.selectModelPlaceholder')"
              :disabled="phase !== 'idle' || !selectedKeyId"
              searchable
              value-key="value"
              label-key="label"
            />
          </div>
        </div>

        <div class="mt-4 flex flex-wrap items-center gap-3">
          <button
            v-if="phase === 'idle'"
            class="btn btn-primary btn-sm"
            :disabled="!canStart"
            data-test="fingerprint-start"
            @click="startDetection"
          >
            {{ t('fingerprint.start') }}
          </button>
          <button v-else class="btn btn-secondary btn-sm" data-test="fingerprint-stop" @click="stopDetection">
            {{ t('fingerprint.stop') }}
          </button>
          <span v-if="phase === 'running' || phase === 'analyzing'" class="text-sm text-gray-500 dark:text-gray-400">
            {{ phase === 'analyzing' ? t('fingerprint.analyzing') : t('fingerprint.running') }}
          </span>
        </div>

        <p v-if="keyLoadError" class="mt-3 text-sm text-red-600 dark:text-red-400">{{ keyLoadError }}</p>

        <div class="mt-4 space-y-1.5 border-t border-gray-100 pt-3 dark:border-gray-800">
          <p class="text-xs leading-relaxed text-gray-500 dark:text-gray-400">
            {{ t('fingerprint.algorithmNote') }}
            <a
              href="https://github.com/Ikaleio/lm-detector"
              target="_blank"
              rel="noopener noreferrer"
              class="font-medium text-indigo-600 hover:underline dark:text-indigo-400"
              data-test="fingerprint-algorithm-link"
            >github.com/Ikaleio/lm-detector</a>
          </p>
          <p class="text-xs leading-relaxed text-amber-600 dark:text-amber-400">
            {{ t('fingerprint.costHint') }}
          </p>
          <p class="text-xs leading-relaxed text-gray-400 dark:text-gray-500">
            {{ t('fingerprint.disclaimer') }}
          </p>
          <p v-if="dataBuiltAt" class="text-xs text-gray-400 dark:text-gray-500">
            {{ t('fingerprint.dataVersion') }}: {{ dataBuiltAt }}
          </p>
        </div>
      </div>

      <!-- 样本进度 -->
      <div v-if="samples.length" class="grid gap-3 sm:grid-cols-3">
        <div
          v-for="(sample, i) in samples"
          :key="i"
          class="card flex flex-col gap-1.5 p-4"
          :data-test="`fingerprint-sample-${i}`"
        >
          <div class="flex items-center justify-between">
            <span class="text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t('fingerprint.sample') }} {{ i + 1 }}
            </span>
            <span
              class="rounded px-1.5 py-0.5 text-xs"
              :class="sampleStateClass(sample.state)"
            >
              {{ sampleStateText(sample.state, sample.charCount) }}
            </span>
          </div>
          <div class="h-1.5 overflow-hidden rounded bg-gray-100 dark:bg-gray-800">
            <div
              v-if="sample.state === 'running'"
              class="h-full w-1/3 animate-pulse rounded bg-indigo-500"
            />
            <div v-else-if="sample.state === 'done'" class="h-full w-full rounded bg-green-500" />
            <div v-else-if="sample.state === 'failed'" class="h-full w-full rounded bg-red-500" />
          </div>
          <p v-if="sample.error" class="truncate text-xs text-red-600 dark:text-red-400" :title="sample.error">
            {{ sample.error }}
          </p>
        </div>
      </div>

      <!-- 错误提示 -->
      <div v-if="fatalError" class="card border-red-300 p-4 dark:border-red-800">
        <p class="text-sm font-medium text-red-600 dark:text-red-400">
          {{ t('fingerprint.loadFailed') }}
        </p>
        <p class="mt-1 text-sm text-red-500 dark:text-red-400">{{ fatalError }}</p>
      </div>

      <!-- 结果区 -->
      <div v-if="analysis" class="card p-5" data-test="fingerprint-result">
        <!-- 不可评分 -->
        <template v-if="!hasRanking">
          <h2 class="text-base font-semibold text-gray-900 dark:text-gray-100">
            {{ decisionTitle }}
          </h2>
          <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">{{ decisionHint }}</p>
        </template>

        <!-- 有排名 -->
        <template v-else>
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="text-base font-semibold text-gray-900 dark:text-gray-100">
              {{ decisionTitle }}
            </h2>
            <span class="text-xs text-gray-400 dark:text-gray-500">
              {{ t('fingerprint.usedOutputs', { count: analysis.used_outputs, total: samples.length }) }}
            </span>
          </div>

          <!-- 一致/不一致提示 -->
          <div
            class="mt-3 rounded-lg p-3 text-sm leading-relaxed"
            :class="
              predictionMatches
                ? 'bg-green-50 text-green-700 dark:bg-green-900/30 dark:text-green-300'
                : 'bg-amber-50 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
            "
          >
            {{
              predictionMatches
                ? t('fingerprint.matchHint', { model: requestedModel })
                : t('fingerprint.mismatchHint', { prediction: analysis.prediction_name || analysis.prediction, model: requestedModel })
            }}
          </div>

          <!-- 最相似模型 + 概率 -->
          <div class="mt-4 grid gap-3 sm:grid-cols-3">
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-gray-800/60">
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('fingerprint.topMatch') }}</p>
              <p class="mt-1 truncate text-lg font-semibold text-gray-900 dark:text-gray-100" :title="analysis.prediction_name || analysis.prediction">
                {{ analysis.prediction_name || analysis.prediction }}
              </p>
            </div>
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-gray-800/60">
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('fingerprint.probability') }}</p>
              <p class="mt-1 text-lg font-semibold text-gray-900 dark:text-gray-100">
                {{ probabilityDisplay }}
              </p>
            </div>
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-gray-800/60">
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('fingerprint.familyMatch') }}</p>
              <p class="mt-1 truncate text-lg font-semibold text-gray-900 dark:text-gray-100">
                {{ analysis.family_prediction_name || analysis.family_prediction }}
              </p>
            </div>
          </div>

          <!-- 排名表 -->
          <h3 class="mt-5 text-sm font-medium text-gray-700 dark:text-gray-300">
            {{ t('fingerprint.ranking') }}
          </h3>
          <div class="mt-2 overflow-x-auto">
            <table class="w-full text-sm">
              <thead>
                <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-gray-700 dark:text-gray-400">
                  <th class="py-2 pr-3 font-medium">#</th>
                  <th class="py-2 pr-3 font-medium">{{ t('fingerprint.rankColModel') }}</th>
                  <th class="py-2 pr-3 font-medium">{{ t('fingerprint.rankColFamily') }}</th>
                  <th class="py-2 pr-3 font-medium">{{ t('fingerprint.rankColScore') }}</th>
                  <th class="py-2 font-medium">{{ t('fingerprint.rankColProb') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="(row, i) in topResults"
                  :key="row.model"
                  class="border-b border-gray-100 dark:border-gray-800"
                  :class="i === 0 && 'font-medium'"
                >
                  <td class="py-2 pr-3 text-gray-400">{{ i + 1 }}</td>
                  <td class="py-2 pr-3 text-gray-900 dark:text-gray-100">{{ row.display_name || row.model }}</td>
                  <td class="py-2 pr-3 text-gray-500 dark:text-gray-400">{{ row.family_name || row.family }}</td>
                  <td class="py-2 pr-3 tabular-nums text-gray-700 dark:text-gray-300">{{ formatScore(row.score) }}</td>
                  <td class="py-2 tabular-nums text-gray-700 dark:text-gray-300">{{ formatProbability(row.probability) }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- 样本有效性 -->
          <h3 class="mt-5 text-sm font-medium text-gray-700 dark:text-gray-300">
            {{ t('fingerprint.diagnostics') }}
          </h3>
          <div class="mt-2 overflow-x-auto">
            <table class="w-full text-sm">
              <thead>
                <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-gray-700 dark:text-gray-400">
                  <th class="py-2 pr-3 font-medium">{{ t('fingerprint.diagColIndex') }}</th>
                  <th class="py-2 pr-3 font-medium">{{ t('fingerprint.diagColParsed') }}</th>
                  <th class="py-2 pr-3 font-medium">{{ t('fingerprint.diagColMinimum') }}</th>
                  <th class="py-2 font-medium">{{ t('fingerprint.diagColAccepted') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="diag in analysis.diagnostics"
                  :key="diag.index"
                  class="border-b border-gray-100 dark:border-gray-800"
                >
                  <td class="py-2 pr-3 text-gray-400">{{ diag.index + 1 }}</td>
                  <td class="py-2 pr-3 tabular-nums text-gray-700 dark:text-gray-300">{{ diag.parsed_numbers }}</td>
                  <td class="py-2 pr-3 tabular-nums text-gray-500 dark:text-gray-400">{{ diag.minimum_numbers }}</td>
                  <td class="py-2">
                    <span :class="diag.accepted ? 'text-green-600 dark:text-green-400' : 'text-red-500 dark:text-red-400'">
                      {{ diag.accepted ? '✓' : '✗' }}
                    </span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>

        <button class="btn btn-secondary btn-sm mt-5" data-test="fingerprint-retry" @click="reset">
          {{ t('fingerprint.retry') }}
        </button>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Select from '@/components/common/Select.vue'
import { keysAPI } from '@/api/keys'
import type { ApiKey } from '@/types'
import {
  fingerprintAPI,
  callChatCompletion,
  listGatewayModels,
  type FingerprintAnalysis
} from '@/api/fingerprint'

const { t } = useI18n()

// ---------- 状态 ----------
type Phase = 'idle' | 'running' | 'analyzing' | 'done'

interface SampleState {
  state: 'waiting' | 'running' | 'done' | 'failed'
  charCount: number
  error?: string
}

const keys = ref<ApiKey[]>([])
const keyOptions = ref<Array<{ value: number; label: string }>>([])
const selectedKeyId = ref<number | null>(null)
const modelOptions = ref<Array<{ value: string; label: string }>>([])
const modelsLoading = ref(false)
const selectedModel = ref<string | null>(null)

const phase = ref<Phase>('idle')
const samples = ref<SampleState[]>([])
const analysis = ref<FingerprintAnalysis | null>(null)
const requestedModel = ref('')
const fatalError = ref('')
const keyLoadError = ref('')
const dataBuiltAt = ref('')

let abortController: AbortController | null = null

// ---------- 派生 ----------
const activeKey = computed(() => keys.value.find((k) => k.id === selectedKeyId.value) || null)
const canStart = computed(() => !!(selectedKeyId.value && selectedModel.value && phase.value === 'idle'))
const hasRanking = computed(
  () => !!analysis.value && (analysis.value.decision === 'scored' || analysis.value.decision === 'partial') && analysis.value.results.length > 0
)
const predictionMatches = computed(
  () => !!analysis.value && !!requestedModel.value && analysis.value.prediction === requestedModel.value
)
const topResults = computed(() => analysis.value?.results.slice(0, 10) ?? [])
const decisionTitle = computed(() => {
  const decision = analysis.value?.decision
  if (decision === 'partial') return t('fingerprint.decisionPartial')
  if (decision === 'unscorable') return t('fingerprint.decisionUnscorable')
  if (decision === 'not_model') return t('fingerprint.decisionNotModel')
  return t('fingerprint.decisionScored')
})
const decisionHint = computed(() => {
  const decision = analysis.value?.decision
  if (decision === 'unscorable') return t('fingerprint.decisionUnscorableHint')
  if (decision === 'not_model') return t('fingerprint.decisionNotModelHint')
  return ''
})
const probabilityDisplay = computed(() => {
  const p = analysis.value?.probability
  if (p == null) return t('fingerprint.probabilityUnavailable')
  return `${Math.round(p * 100)}%`
})

// ---------- 工具 ----------
function formatScore(score: number): string {
  return score.toFixed(4)
}

function formatProbability(p: number | null): string {
  return p == null ? '-' : `${(p * 100).toFixed(1)}%`
}

function sampleStateClass(state: SampleState['state']): string {
  switch (state) {
    case 'running':
      return 'bg-indigo-50 text-indigo-600 dark:bg-indigo-900/40 dark:text-indigo-300'
    case 'done':
      return 'bg-green-50 text-green-600 dark:bg-green-900/40 dark:text-green-300'
    case 'failed':
      return 'bg-red-50 text-red-600 dark:bg-red-900/40 dark:text-red-300'
    default:
      return 'bg-gray-100 text-gray-500 dark:bg-gray-800 dark:text-gray-400'
  }
}

function sampleStateText(state: SampleState['state'], charCount: number): string {
  switch (state) {
    case 'running':
      return t('fingerprint.sampleRunning')
    case 'done':
      return t('fingerprint.sampleChars', { count: charCount })
    case 'failed':
      return t('fingerprint.sampleFailed')
    default:
      return t('fingerprint.sampleWaiting')
  }
}

// ---------- 数据加载 ----------
onMounted(async () => {
  fingerprintAPI
    .getInfo()
    .then((info) => {
      dataBuiltAt.value = info.built_at
    })
    .catch(() => {
      // 数据版本仅展示用途，加载失败不阻塞页面
    })

  try {
    const page = await keysAPI.list(1, 100, { status: 'active' })
    keys.value = page.items || []
    if (!keys.value.length) {
      keyLoadError.value = t('fingerprint.noKeys')
      return
    }
    keyOptions.value = keys.value.map((k) => ({
      value: k.id,
      label: k.group?.name ? `${k.name}（${k.group.name}）` : k.name
    }))
    selectedKeyId.value = keys.value[0].id
    await onKeyChange(selectedKeyId.value)
  } catch (err) {
    keyLoadError.value = t('fingerprint.loadModelsFailed')
    console.error('load keys failed', err)
  }
})

async function onKeyChange(keyId: number | string | boolean | null): Promise<void> {
  modelOptions.value = []
  selectedModel.value = null
  const key = keys.value.find((k) => k.id === Number(keyId))
  if (!key?.key) return
  modelsLoading.value = true
  try {
    const models = await listGatewayModels(key.key)
    modelOptions.value = models.map((m) => ({ value: m, label: m }))
    if (models.length) selectedModel.value = models[0]
    keyLoadError.value = ''
  } catch (err) {
    keyLoadError.value = t('fingerprint.loadModelsFailed')
    console.error('load gateway models failed', err)
  } finally {
    modelsLoading.value = false
  }
}

// ---------- 检测流程 ----------
async function startDetection(): Promise<void> {
  const key = activeKey.value
  const model = selectedModel.value
  if (!key?.key || !model) return

  reset()
  requestedModel.value = model
  phase.value = 'running'
  samples.value = Array.from({ length: 3 }, () => ({ state: 'running' as const, charCount: 0 }))
  abortController = new AbortController()

  try {
    const challenges = await fingerprintAPI.getChallenges()
    if (phase.value !== 'running') return

    // 3 条挑战并行直调网关（用户密钥计费）
    const replies = await Promise.allSettled(
      challenges.map((challenge, i) =>
        callChatCompletion(key.key, model, challenge.prompt, abortController?.signal).then((text) => {
          samples.value[i] = { state: 'done', charCount: text.length }
          return { text, expected_count: challenge.expected_count }
        }).catch((err: unknown) => {
          const message = err instanceof Error ? err.message : String(err)
          samples.value[i] = { state: 'failed', charCount: 0, error: message }
          throw err
        })
      )
    )

    if (phase.value !== 'running') return

    const outputs = replies
      .filter((r): r is PromiseFulfilledResult<{ text: string; expected_count: number }> => r.status === 'fulfilled')
      .map((r) => r.value)
    if (!outputs.length) {
      const first = replies[0] as PromiseRejectedResult
      const message = first?.reason instanceof Error ? first.reason.message : String(first?.reason ?? '')
      fatalError.value = t('fingerprint.failed', { message })
      phase.value = 'done'
      return
    }

    phase.value = 'analyzing'
    const result = await fingerprintAPI.analyze(model, outputs)
    if (!abortController) return // 检测中用户已停止，丢弃结果
    analysis.value = result
    phase.value = 'done'
  } catch (err) {
    if (!abortController) return // 用户已主动停止
    const message = err instanceof Error ? err.message : String(err)
    fatalError.value = t('fingerprint.failed', { message })
    phase.value = 'done'
  }
}

function stopDetection(): void {
  abortController?.abort()
  abortController = null
  phase.value = 'idle'
  samples.value = []
  analysis.value = null
  fatalError.value = ''
}

function reset(): void {
  abortController?.abort()
  abortController = null
  phase.value = 'idle'
  samples.value = []
  analysis.value = null
  fatalError.value = ''
}
</script>

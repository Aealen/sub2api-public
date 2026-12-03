<template>
  <AppLayout>
    <div class="mx-auto w-full max-w-5xl space-y-6 px-4 py-6">
      <!-- 页头 -->
      <div>
        <h1 class="page-title">{{ t('fingerprint.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          {{ t('fingerprint.description') }}
        </p>
        <div
          class="mt-3 inline-flex items-center gap-1 rounded-xl border border-gray-200 bg-gray-50/80 p-1 dark:border-gray-700/80 dark:bg-gray-800/60"
        >
          <button
            class="group flex items-center gap-1.5 rounded-lg px-4 py-1.5 text-sm font-medium transition-all duration-200"
            :class="
              mode === 'fingerprint'
                ? 'bg-gradient-to-r from-violet-600 to-fuchsia-600 text-white shadow-md shadow-violet-500/25'
                : 'text-gray-500 hover:bg-white hover:text-gray-700 dark:text-gray-400 dark:hover:bg-gray-700/60 dark:hover:text-gray-200'
            "
            data-test="fingerprint-tab-fingerprint"
            @click="switchMode('fingerprint')"
          >
            <svg
              class="h-4 w-4"
              :class="mode === 'fingerprint' ? 'text-white' : 'text-gray-400 group-hover:text-gray-500 dark:group-hover:text-gray-300'"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="1.8"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M7.864 4.243a7.5 7.5 0 019.136 7.257 7.5 7.5 0 01-6.75 7.458M6 12a6 6 0 1112 0c0 1.657-.253 3.245-.722 4.743M9.5 21c1.232 0 2.384-.27 3.427-.75M9 12a3 3 0 106 0c0 4.418-1.34 8.548-3.654 11.953M9.75 21c0 1.242-.34 2.405-.937 3.4"
              />
            </svg>
            {{ t('fingerprint.tabFingerprint') }}
          </button>
          <button
            class="group flex items-center gap-1.5 rounded-lg px-4 py-1.5 text-sm font-medium transition-all duration-200"
            :class="
              mode === 'drawing'
                ? 'bg-gradient-to-r from-violet-600 to-fuchsia-600 text-white shadow-md shadow-violet-500/25'
                : 'text-gray-500 hover:bg-white hover:text-gray-700 dark:text-gray-400 dark:hover:bg-gray-700/60 dark:hover:text-gray-200'
            "
            data-test="fingerprint-tab-drawing"
            @click="switchMode('drawing')"
          >
            <svg
              class="h-4 w-4"
              :class="mode === 'drawing' ? 'text-white' : 'text-gray-400 group-hover:text-gray-500 dark:group-hover:text-gray-300'"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="1.8"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M9.53 16.122a3 3 0 00-5.78 1.128 2.25 2.25 0 01-2.4 2.245 4.5 4.5 0 008.4-2.245c0-.399-.078-.78-.22-1.128zm0 0a15.998 15.998 0 003.388-1.62m-5.043-.025a15.994 15.994 0 011.622-3.395m3.42 3.42a15.995 15.995 0 004.764-4.648l3.876-5.814a1.151 1.151 0 00-1.597-1.597L14.146 6.32a15.996 15.996 0 00-4.649 4.763m3.42 3.42a6.776 6.776 0 00-3.42-3.42"
              />
            </svg>
            {{ t('fingerprint.tabDrawing') }}
          </button>
          <button
            class="group flex items-center gap-1.5 rounded-lg px-4 py-1.5 text-sm font-medium transition-all duration-200"
            :class="
              mode === 'overview'
                ? 'bg-gradient-to-r from-violet-600 to-fuchsia-600 text-white shadow-md shadow-violet-500/25'
                : 'text-gray-500 hover:bg-white hover:text-gray-700 dark:text-gray-400 dark:hover:bg-gray-700/60 dark:hover:text-gray-200'
            "
            data-test="fingerprint-tab-overview"
            @click="switchMode('overview')"
          >
            <svg
              class="h-4 w-4"
              :class="mode === 'overview' ? 'text-white' : 'text-gray-400 group-hover:text-gray-500 dark:group-hover:text-gray-300'"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="1.8"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M3 13.125C3 12.504 3.504 12 4.125 12h2.25c.621 0 1.125.504 1.125 1.125v6.75C7.5 20.496 6.996 21 6.375 21h-2.25A1.125 1.125 0 013 19.875v-6.75zM9.75 8.625c0-.621.504-1.125 1.125-1.125h2.25c.621 0 1.125.504 1.125 1.125v11.25c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V8.625zM16.5 4.125c0-.621.504-1.125 1.125-1.125h2.25C20.496 3 21 3.504 21 4.125v15.75c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V4.125z"
              />
            </svg>
            {{ t('fingerprint.tabOverview') }}
          </button>
        </div>
      </div>

      <!-- 配置区 -->
      <div v-if="mode !== 'overview'" class="card p-5">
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
              searchable
              :search-placeholder="t('fingerprint.searchKeyPlaceholder')"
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
              :search-placeholder="t('fingerprint.searchModelPlaceholder')"
              value-key="value"
              label-key="label"
            />
          </div>
        </div>

        <div v-if="mode === 'fingerprint'" class="mt-4 flex flex-wrap items-center gap-3">
          <button
            v-if="phase === 'idle'"
            class="btn btn-primary btn-sm"
            :disabled="!canStart"
            data-test="fingerprint-start"
            @click="startDetection"
          >
            {{ t('fingerprint.start') }}
          </button>
          <!-- 停止按钮仅在检测进行中（running/analyzing）显示；
               完成（done）后改为「重新检测」，避免残留误导性状态 -->
          <button
            v-else-if="phase === 'running' || phase === 'analyzing'"
            class="btn btn-secondary btn-sm"
            data-test="fingerprint-stop"
            @click="stopDetection"
          >
            {{ t('fingerprint.stop') }}
          </button>
          <button
            v-else
            class="btn btn-secondary btn-sm"
            data-test="fingerprint-restart"
            @click="reset"
          >
            {{ t('fingerprint.retry') }}
          </button>
          <span v-if="phase === 'running' || phase === 'analyzing'" class="text-sm text-gray-500 dark:text-gray-400">
            {{ phase === 'analyzing' ? t('fingerprint.analyzing') : t('fingerprint.running') }}
          </span>
        </div>

        <p v-if="keyLoadError" class="mt-3 text-sm text-red-600 dark:text-red-400">{{ keyLoadError }}</p>

        <div v-if="mode === 'fingerprint'" class="mt-4 space-y-1.5 border-t border-gray-100 pt-3 dark:border-gray-800">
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

      <!-- 样本卡（提示词 + 回复，样式对齐 lm.ikale.io） -->
      <div v-if="mode === 'fingerprint' && samples.length" class="grid gap-4 lg:grid-cols-3">
        <div
          v-for="(sample, i) in samples"
          :key="i"
          class="card flex flex-col overflow-hidden"
          :data-test="`fingerprint-sample-${i}`"
        >
          <!-- 头部 -->
          <div class="flex items-center justify-between border-b border-gray-100 px-4 py-3 dark:border-gray-800">
            <span class="text-sm font-semibold text-gray-900 dark:text-gray-100">
              {{ t('fingerprint.sample') }} {{ i + 1 }}
            </span>
            <div class="flex items-center gap-1.5">
              <button
                v-if="phase === 'idle' && sample.prompt"
                class="rounded p-1 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-gray-800 dark:hover:text-gray-300"
                :title="t('fingerprint.refreshPrompt')"
                :data-test="`fingerprint-refresh-${i}`"
                @click="refreshSample(i)"
              >
                <svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
                  />
                </svg>
              </button>
              <span class="rounded-full px-2 py-0.5 text-xs" :class="sampleStateClass(sample.state)">
                {{ sampleStateText(sample.state) }}
              </span>
            </div>
          </div>

          <!-- 提示词 -->
          <div class="border-b border-gray-100 px-4 py-3 dark:border-gray-800">
            <div class="flex items-center justify-between">
              <span class="text-xs font-medium text-gray-500 dark:text-gray-400">
                {{ t('fingerprint.promptLabel') }}
              </span>
              <button
                v-if="sample.prompt"
                class="flex items-center gap-1 text-xs text-indigo-600 hover:underline dark:text-indigo-400"
                :data-test="`fingerprint-copy-${i}`"
                @click="copyPrompt(i, sample.prompt)"
              >
                {{ copiedIndex === i ? t('fingerprint.copied') : t('fingerprint.copy') }}
              </button>
            </div>
            <p
              class="mt-2 whitespace-pre-wrap break-words text-sm leading-relaxed text-gray-700 dark:text-gray-300"
              :class="!sample.expanded && 'line-clamp-4'"
            >
              {{ sample.prompt || '…' }}
            </p>
            <button
              v-if="sample.prompt"
              class="mt-1 text-xs text-gray-400 hover:text-gray-600 dark:text-gray-500 dark:hover:text-gray-300"
              @click="sample.expanded = !sample.expanded"
            >
              {{ sample.expanded ? t('fingerprint.collapse') : t('fingerprint.expand') }}
            </button>
            <p class="mt-2 text-xs text-gray-400 dark:text-gray-500">
              {{ t('fingerprint.promptLanguageNote') }}
            </p>
          </div>

          <!-- 回复 -->
          <div class="flex flex-1 flex-col px-4 py-3">
            <span class="text-xs font-medium text-gray-500 dark:text-gray-400">
              {{ t('fingerprint.replyLabel') }}
            </span>
            <div
              class="bg-checker mt-2 min-h-44 flex-1 overflow-hidden rounded-md border border-gray-100 dark:border-gray-800"
            >
              <div
                v-if="sample.state === 'waiting'"
                class="flex h-full min-h-40 items-center justify-center p-2 text-sm text-gray-400 dark:text-gray-500"
              >
                {{ t('fingerprint.waitingSample') }}
              </div>
              <div
                v-else-if="sample.state === 'running'"
                class="relative h-full min-h-40 bg-slate-950"
              >
                <!-- 首 token 未到：霓虹字符动画；已收到流式文本：实时展示 -->
                <template v-if="!sample.text">
                  <NeonGlyphs
                    :colors="neonColors"
                    characters="0123456789#$%&amp;*+=&lt;&gt;"
                    :cell-size="14"
                    :density="0.22"
                    :glow="1.1"
                    :speed="0.22"
                    :brightness="1.15"
                    :aberration="0"
                    :mouse-interaction="false"
                    :burst-on-click="false"
                    :dpr="1.5"
                  />
                  <div class="absolute inset-0 flex items-center justify-center">
                    <span class="neon-loading-text text-sm font-medium text-white/90">
                      {{ t('fingerprint.sampleRunning') }}
                    </span>
                  </div>
                </template>
                <pre
                  v-else
                  class="h-full max-h-72 overflow-auto whitespace-pre-wrap break-words p-2 font-mono text-xs leading-relaxed text-gray-200"
                >{{ sample.text }}</pre>
              </div>
              <pre
                v-else-if="sample.text"
                class="h-full max-h-72 overflow-auto whitespace-pre-wrap break-words p-2 font-mono text-xs leading-relaxed text-gray-700 dark:text-gray-300"
              >{{ sample.text }}</pre>
              <div
                v-else
                class="flex h-full min-h-40 items-center justify-center p-2 text-center text-xs text-red-500 dark:text-red-400"
              >
                {{ sample.error || t('fingerprint.sampleFailed') }}
              </div>
            </div>
            <p class="mt-2 flex flex-wrap items-center gap-x-1.5 text-xs text-gray-400 dark:text-gray-500">
              <span>{{ t('fingerprint.numberCount', { count: countNumbers(sample.text) }) }}</span>
              <template v-if="sample.ttftMs != null">
                <span>·</span>
                <span>{{ t('fingerprint.ttft', { seconds: (sample.ttftMs / 1000).toFixed(1) }) }}</span>
              </template>
              <template v-if="sample.tokPerSec != null">
                <span>·</span>
                <span>{{ Math.round(sample.tokPerSec) }} tok/s</span>
              </template>
            </p>
          </div>
        </div>
      </div>

      <!-- 错误提示 -->
      <div v-if="mode === 'fingerprint' && fatalError" class="card border-red-300 p-4 dark:border-red-800">
        <p class="text-sm font-medium text-red-600 dark:text-red-400">
          {{ t('fingerprint.loadFailed') }}
        </p>
        <p class="mt-1 text-sm text-red-500 dark:text-red-400">{{ fatalError }}</p>
      </div>

      <!-- 结果区 -->
      <div
        v-if="mode === 'fingerprint' && analysis"
        ref="resultCardRef"
        class="card p-5"
        data-test="fingerprint-result"
      >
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

      <!-- 画图检测 ( 鹈鹕绘制 ) -->
      <!-- 画图检测：绘制样本（提示词 + 操作） -->
      <div v-if="mode === 'drawing'" class="card p-5" data-test="drawing-panel">
        <div class="flex items-center justify-between">
          <h2 class="text-base font-semibold text-gray-900 dark:text-gray-100">
            {{ t('fingerprint.drawingSample') }}
          </h2>
          <span class="text-xs text-gray-400 dark:text-gray-500">
            {{ t('fingerprint.sample') }} 1
          </span>
        </div>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('fingerprint.drawingDesc') }}</p>

        <div class="mt-4 border-t border-gray-100 pt-3 dark:border-gray-800">
          <div class="flex items-center justify-between">
            <span class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('fingerprint.promptLabel') }}</span>
            <button
              class="flex items-center gap-1 text-xs text-indigo-600 hover:underline dark:text-indigo-400"
              data-test="drawing-copy"
              @click="copyDrawingPrompt"
            >
              {{ drawingCopied ? t('fingerprint.copied') : t('fingerprint.copy') }}
            </button>
          </div>
          <p
            class="mt-2 whitespace-pre-wrap break-words text-sm leading-relaxed text-gray-700 dark:text-gray-300"
            :class="!drawingPromptExpanded && 'line-clamp-4'"
          >
            {{ DRAWING_PROMPT }}
          </p>
          <button
            class="mt-1 text-xs text-gray-400 hover:text-gray-600 dark:text-gray-500 dark:hover:text-gray-300"
            @click="drawingPromptExpanded = !drawingPromptExpanded"
          >
            {{ drawingPromptExpanded ? t('fingerprint.collapse') : t('fingerprint.expand') }}
          </button>
          <p class="mt-2 text-xs text-gray-400 dark:text-gray-500">{{ t('fingerprint.drawingPromptNote') }}</p>
        </div>

        <div class="mt-4 flex flex-wrap items-center gap-3">
          <button
            v-if="drawingPhase !== 'running'"
            class="btn btn-primary btn-sm"
            :disabled="!canDraw"
            data-test="drawing-start"
            @click="startDrawing"
          >
            {{ drawingPhase === 'done' ? t('fingerprint.drawingRetry') : t('fingerprint.drawingStart') }}
          </button>
          <button
            v-else
            class="btn btn-secondary btn-sm"
            data-test="drawing-stop"
            @click="stopDrawing"
          >
            {{ t('fingerprint.drawingStop') }}
          </button>
          <span v-if="drawingPhase === 'running'" class="text-sm text-gray-500 dark:text-gray-400">
            {{ t('fingerprint.drawingRunning') }}
          </span>
        </div>
      </div>

      <!-- 画图检测：绘制结果 -->
      <div
        v-if="mode === 'drawing' && (drawingPhase === 'running' || drawingHtml || drawingError)"
        ref="drawingPanelRef"
        class="card p-5"
        data-test="drawing-result-panel"
      >
        <h2 class="text-base font-semibold text-gray-900 dark:text-gray-100">
          {{ t('fingerprint.drawingResult') }}
        </h2>

        <div
          v-if="drawingPhase === 'running'"
          class="relative mt-4 h-64 overflow-hidden rounded-md border border-gray-100 bg-slate-950 dark:border-gray-800"
        >
          <NeonGlyphs
            :colors="neonColors"
            characters="0123456789#"
            :cell-size="16"
            :density="0.18"
            :glow="1.1"
            :speed="0.2"
            :brightness="1.1"
            :aberration="0"
            :mouse-interaction="false"
            :burst-on-click="false"
            :dpr="1.5"
          />
          <div class="absolute inset-0 flex items-center justify-center">
            <span class="neon-loading-text text-sm font-medium text-white/90">
              {{ t('fingerprint.drawingRunning') }}
            </span>
          </div>
        </div>

        <div v-else-if="drawingHtml" class="mt-4" data-test="drawing-result">
          <div
            class="drawing-frame-lg w-full rounded-md border border-gray-200 dark:border-gray-700"
          >
            <iframe :srcdoc="drawingFitHtml(drawingHtml)" sandbox="allow-scripts" title="drawing-result" />
          </div>
          <button
            class="mt-2 text-xs text-indigo-600 hover:underline dark:text-indigo-400"
            @click="drawingShowCode = !drawingShowCode"
          >
            {{ drawingShowCode ? t('fingerprint.drawingHideCode') : t('fingerprint.drawingShowCode') }}
          </button>
          <pre
            v-if="drawingShowCode"
            class="mt-2 max-h-80 overflow-auto rounded bg-gray-50 p-3 text-xs dark:bg-gray-900"
          >{{ drawingRaw }}</pre>
        </div>

        <div
          v-else-if="drawingError"
          class="mt-4 rounded-md border border-red-200 bg-red-50 p-3 text-sm text-red-600 dark:border-red-800 dark:bg-red-900/20 dark:text-red-400"
        >
          {{ drawingError }}
        </div>
      </div>

      <!-- 全站记录概览（按分组聚合的检测条带） -->
      <div v-if="mode === 'overview'" class="space-y-4" data-test="overview-panel">
        <div
          v-if="overviewLoading && !overviewGroups.length"
          class="card p-8 text-center text-sm text-gray-400 dark:text-gray-500"
        >
          {{ t('fingerprint.recordsLoading') }}
        </div>
        <div
          v-else-if="!overviewGroups.length"
          class="card p-8 text-center text-sm text-gray-400 dark:text-gray-500"
        >
          {{ t('fingerprint.overviewEmpty') }}
        </div>
        <div v-for="g in overviewGroups" :key="g.group_id" class="card p-5">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <h3 class="text-sm font-semibold text-gray-900 dark:text-gray-100">{{ g.group_name }}</h3>
              <span
                v-if="overviewStats(g.records, 'fingerprint').total"
                class="inline-flex items-center gap-1 rounded-full bg-gray-100 px-2 py-0.5 text-xs dark:bg-gray-800"
                :title="t('fingerprint.overviewStatHint')"
              >
                <span class="text-gray-500 dark:text-gray-400">{{ t('fingerprint.recordsKindFingerprint') }}</span>
                <b
                  :class="
                    overviewStats(g.records, 'fingerprint').ok === overviewStats(g.records, 'fingerprint').total
                      ? 'text-emerald-500'
                      : overviewStats(g.records, 'fingerprint').ok > 0
                        ? 'text-amber-500'
                        : 'text-rose-500'
                  "
                >{{ overviewStats(g.records, 'fingerprint').ok }}/{{ overviewStats(g.records, 'fingerprint').total }}</b>
              </span>
              <span
                v-if="overviewStats(g.records, 'drawing').total"
                class="inline-flex items-center gap-1 rounded-full bg-gray-100 px-2 py-0.5 text-xs dark:bg-gray-800"
                :title="t('fingerprint.overviewStatHint')"
              >
                <span class="text-gray-500 dark:text-gray-400">{{ t('fingerprint.recordsKindDrawing') }}</span>
                <b
                  :class="
                    overviewStats(g.records, 'drawing').ok === overviewStats(g.records, 'drawing').total
                      ? 'text-emerald-500'
                      : overviewStats(g.records, 'drawing').ok > 0
                        ? 'text-amber-500'
                        : 'text-rose-500'
                  "
                >{{ overviewStats(g.records, 'drawing').ok }}/{{ overviewStats(g.records, 'drawing').total }}</b>
              </span>
            </div>
            <div class="flex items-center gap-3 text-[11px] text-gray-400 dark:text-gray-500">
              <span class="inline-flex items-center gap-1">
                <span class="h-2 w-2 rounded-sm bg-emerald-500" />{{ t('fingerprint.legendGood') }}
              </span>
              <span class="inline-flex items-center gap-1">
                <span class="h-2 w-2 rounded-sm bg-sky-500" />{{ t('fingerprint.legendPartial') }}
              </span>
              <span class="inline-flex items-center gap-1">
                <span class="h-2 w-2 rounded-sm bg-rose-500" />{{ t('fingerprint.legendBad') }}
              </span>
            </div>
          </div>
          <div class="mt-3 flex flex-col gap-2 lg:flex-row lg:items-center lg:gap-4">
            <!-- 指纹检测条带（最近 20 次） -->
            <div class="flex min-w-0 flex-1 items-center gap-2">
              <span class="w-9 flex-shrink-0 text-[11px] text-gray-400 dark:text-gray-500">
                {{ t('fingerprint.recordsKindFingerprint') }}
              </span>
              <div
                class="flex min-h-[18px] flex-1 items-end gap-1 overflow-x-auto py-0.5"
                data-test="overview-bars-fingerprint"
              >
                <div
                  v-for="r in overviewRecent(g.records, 'fingerprint')"
                  :key="r.id"
                  class="h-7 w-2.5 flex-shrink-0 cursor-pointer rounded-sm transition-transform duration-150 ease-out hover:scale-y-110 hover:brightness-110"
                  :class="barClass(r)"
                  @mouseenter="showOverviewTip($event, r)"
                  @mouseleave="hideOverviewTip"
                  @click="toggleOverviewPin($event, r)"
                />
                <span
                  v-if="!overviewRecent(g.records, 'fingerprint').length"
                  class="text-[11px] text-gray-300 dark:text-gray-600"
                >—</span>
              </div>
            </div>
            <div class="hidden h-6 w-px flex-shrink-0 bg-gray-100 dark:bg-gray-700/60 lg:block" />
            <!-- 画图检测条带（最近 20 次） -->
            <div class="flex min-w-0 flex-1 items-center gap-2">
              <span class="w-9 flex-shrink-0 text-[11px] text-gray-400 dark:text-gray-500">
                {{ t('fingerprint.recordsKindDrawing') }}
              </span>
              <div
                class="flex min-h-[18px] flex-1 items-end gap-1 overflow-x-auto py-0.5"
                data-test="overview-bars-drawing"
              >
                <div
                  v-for="r in overviewRecent(g.records, 'drawing')"
                  :key="r.id"
                  class="h-7 w-2.5 flex-shrink-0 cursor-pointer rounded-sm transition-transform duration-150 ease-out hover:scale-y-110 hover:brightness-110"
                  :class="barClass(r)"
                  @mouseenter="showOverviewTip($event, r)"
                  @mouseleave="hideOverviewTip"
                  @click="toggleOverviewPin($event, r)"
                />
                <span
                  v-if="!overviewRecent(g.records, 'drawing').length"
                  class="text-[11px] text-gray-300 dark:text-gray-600"
                >—</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 检测点气泡（hover 预览 / 点击固定） -->
      <Teleport to="body">
        <div
          v-if="overviewTip"
          data-test="overview-tip"
          class="fixed z-[80]"
          :class="[
            overviewTip.below ? 'pt-2' : '-translate-y-full pb-2',
            overviewTip.align === 'center' ? '-translate-x-1/2' : overviewTip.align === 'left' ? 'translate-x-0' : '-translate-x-full'
          ]"
          :style="{
            left: overviewTip.x + 'px',
            top: (overviewTip.below ? overviewTip.y2 : overviewTip.y) + 'px'
          }"
          @mouseleave="overviewTip && !overviewTip.pinned && (overviewTip = null)"
        >
          <div
            class="w-80 overflow-hidden rounded-xl border border-gray-200 bg-white text-xs shadow-xl dark:border-gray-700 dark:bg-gray-900"
          >
            <!-- 头部：时间 + 类型 -->
            <div
              class="flex items-center justify-between gap-2 border-b border-gray-100 bg-gray-50/70 px-3 py-2 dark:border-gray-800 dark:bg-gray-800/40"
            >
              <span class="font-medium text-gray-900 dark:text-white">
                {{ formatRecordTime(overviewTip.record.created_at) }}
              </span>
              <span
                class="rounded-full px-1.5 py-0.5 text-[10px] font-medium"
                :class="
                  overviewTip.record.kind === 'drawing'
                    ? 'bg-indigo-50 text-indigo-500 dark:bg-indigo-900/40 dark:text-indigo-300'
                    : 'bg-gray-100 text-gray-500 dark:bg-gray-800 dark:text-gray-400'
                "
              >
                {{
                  overviewTip.record.kind === 'drawing'
                    ? t('fingerprint.recordsKindDrawing')
                    : t('fingerprint.recordsKindFingerprint')
                }}
              </span>
            </div>

            <!-- 检测信息 -->
            <div class="space-y-1 px-3 py-2">
              <div class="flex items-start gap-2">
                <span class="w-14 flex-shrink-0 text-gray-400 dark:text-gray-500">{{ t('fingerprint.overviewModelLabel') }}</span>
                <span class="break-all font-mono text-gray-700 dark:text-gray-200">{{ overviewTip.record.model }}</span>
              </div>
              <div class="flex items-start gap-2">
                <span class="w-14 flex-shrink-0 text-gray-400 dark:text-gray-500">{{ t('fingerprint.testerLabel') }}</span>
                <span class="break-all text-gray-600 dark:text-gray-300">{{ overviewTip.record.user_email_masked || '-' }}</span>
              </div>
              <div v-if="overviewPrompt(overviewTip.record)" class="flex items-start gap-2">
                <span class="w-14 flex-shrink-0 text-gray-400 dark:text-gray-500">{{ t('fingerprint.overviewInput') }}</span>
                <span
                  class="line-clamp-2 text-[11px] leading-snug text-gray-500 dark:text-gray-400"
                  :title="overviewPrompt(overviewTip.record)"
                >{{ overviewPrompt(overviewTip.record).slice(0, 90) }}{{ overviewPrompt(overviewTip.record).length > 90 ? '…' : '' }}</span>
              </div>
            </div>

            <!-- 画图：绘制结果 -->
            <div
              v-if="overviewTip.record.kind === 'drawing'"
              class="border-t border-gray-100 px-3 py-2 dark:border-gray-800"
            >
              <p class="mb-1.5 text-[10px] font-medium uppercase tracking-wide text-gray-400 dark:text-gray-500">
                {{ t('fingerprint.overviewDrawingLabel') }}
              </p>
              <div
                v-if="overviewTip.record.result?.html"
                class="drawing-frame-lg w-full rounded border border-gray-200 dark:border-gray-700"
              >
                <iframe :srcdoc="drawingThumbHtml(overviewTip.record)" sandbox="allow-scripts" title="overview-drawing" />
              </div>
              <p v-else class="text-rose-500 dark:text-rose-400">
                {{ overviewTip.record.result?.error || t('fingerprint.sampleFailed') }}
              </p>
            </div>

            <!-- 指纹：检测结果 -->
            <template v-else>
              <div class="border-t border-gray-100 px-3 py-2 dark:border-gray-800">
                <p class="mb-1.5 text-[10px] font-medium uppercase tracking-wide text-gray-400 dark:text-gray-500">
                  {{ t('fingerprint.overviewResultLabel') }}
                </p>
                <div class="flex flex-wrap items-center gap-1.5">
                  <span class="break-all font-mono text-[13px] font-semibold" :class="matchTextClass(matchState(overviewTip.record))">
                    {{ overviewTip.record.prediction_name || overviewTip.record.prediction || '-' }}
                  </span>
                  <span
                    v-if="overviewTip.record.prediction"
                    class="inline-flex items-center rounded px-1.5 py-0.5 text-[10px] font-medium"
                    :class="matchBadgeClass(matchState(overviewTip.record))"
                  >{{ matchText(matchState(overviewTip.record)) }}</span>
                </div>
                <div class="mt-1.5 flex gap-4 text-[11px] text-gray-500 dark:text-gray-400">
                  <span>
                    {{ t('fingerprint.probability') }}
                    <b class="text-gray-700 dark:text-gray-200">{{ overviewProbability(overviewTip.record) }}</b>
                  </span>
                  <span>
                    {{ t('fingerprint.overviewSamplesLabel') }}
                    <b class="text-gray-700 dark:text-gray-200">{{ overviewTip.record.used_outputs }}/{{ overviewTip.record.total_outputs }}</b>
                  </span>
                </div>
              </div>

              <!-- 指纹：候选相似度（条形对比） -->
              <div
                v-if="overviewTopResults(overviewTip.record).length"
                class="border-t border-gray-100 px-3 py-2 dark:border-gray-800"
              >
                <p class="mb-1.5 text-[10px] font-medium uppercase tracking-wide text-gray-400 dark:text-gray-500">
                  {{ t('fingerprint.overviewRankingLabel') }}
                </p>
                <div class="space-y-1.5">
                  <div v-for="(sr, si) in overviewTopResults(overviewTip.record)" :key="sr.model">
                    <div class="flex items-center justify-between gap-2 text-[11px]">
                      <span class="flex min-w-0 items-center gap-1.5">
                        <span
                          class="flex h-4 w-4 flex-shrink-0 items-center justify-center rounded-full bg-gray-100 text-[9px] text-gray-500 dark:bg-gray-800 dark:text-gray-400"
                        >{{ si + 1 }}</span>
                        <span class="truncate text-gray-600 dark:text-gray-300">{{ sr.model }}</span>
                      </span>
                      <span class="flex-shrink-0 tabular-nums text-gray-400 dark:text-gray-500">
                        {{ sr.score.toFixed(2) }}
                        <span v-if="sr.probability != null"> · {{ (sr.probability * 100).toFixed(0) }}%</span>
                      </span>
                    </div>
                    <div class="mt-0.5 h-1 overflow-hidden rounded bg-gray-100 dark:bg-gray-800">
                      <div
                        class="h-full rounded transition-all"
                        :class="si === 0 ? 'bg-emerald-500' : 'bg-gray-400 dark:bg-gray-500'"
                        :style="{ width: scoreBarWidth(sr.score, overviewTopResults(overviewTip.record)) }"
                      />
                    </div>
                  </div>
                </div>
              </div>
            </template>
          </div>
        </div>
      </Teleport>

      <!-- 检测记录 -->
      <div v-if="mode !== 'overview'" class="card p-5" data-test="fingerprint-records">
        <div class="flex items-center justify-between">
          <h2 class="text-base font-semibold text-gray-900 dark:text-gray-100">
            {{ t('fingerprint.recordsTitle') }}
          </h2>
          <span class="text-xs text-gray-400 dark:text-gray-500">{{ t('fingerprint.recordsHint') }}</span>
        </div>
        <p
          v-if="recordsLoading && !records.length"
          class="mt-4 text-sm text-gray-400 dark:text-gray-500"
        >
          {{ t('fingerprint.recordsLoading') }}
        </p>
        <p v-else-if="!records.length" class="mt-4 text-sm text-gray-400 dark:text-gray-500">
          {{ t('fingerprint.recordsEmpty') }}
        </p>
        <div v-else class="mt-3 overflow-x-auto">
          <table class="w-full text-sm">
            <thead>
              <tr
                class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-gray-700 dark:text-gray-400"
              >
                <th class="py-2 pr-3 font-medium">{{ t('fingerprint.recordsColTime') }}</th>
                <th class="py-2 pr-3 font-medium">{{ t('fingerprint.recordsColKind') }}</th>
                <th class="py-2 pr-3 font-medium">{{ t('fingerprint.recordsColModel') }}</th>
                <th class="py-2 pr-3 font-medium">{{ t('fingerprint.recordsColResult') }}</th>
                <th class="py-2 pr-3 font-medium">{{ t('fingerprint.recordsColProbability') }}</th>
                <th class="py-2 pr-3 font-medium">{{ t('fingerprint.recordsColSamples') }}</th>
                <th class="py-2 pr-3 font-medium">{{ t('fingerprint.recordsColKey') }}</th>
                <th class="py-2 font-medium"></th>
              </tr>
            </thead>
            <tbody>
              <template v-for="r in records" :key="r.id">
                <tr class="border-b border-gray-100 dark:border-gray-800">
                  <td class="whitespace-nowrap py-2 pr-3 tabular-nums text-gray-500 dark:text-gray-400">
                    {{ formatRecordTime(r.created_at) }}
                  </td>
                  <td class="py-2 pr-3">
                    <span
                      class="rounded-full px-2 py-0.5 text-xs"
                      :class="
                        r.kind === 'drawing'
                          ? 'bg-indigo-50 text-indigo-600 dark:bg-indigo-900/40 dark:text-indigo-300'
                          : 'bg-gray-100 text-gray-500 dark:bg-gray-800 dark:text-gray-400'
                      "
                    >
                      {{
                        r.kind === 'drawing'
                          ? t('fingerprint.recordsKindDrawing')
                          : t('fingerprint.recordsKindFingerprint')
                      }}
                    </span>
                  </td>
                  <td class="py-2 pr-3 text-gray-900 dark:text-gray-100">{{ r.model }}</td>
                  <td class="py-2 pr-3">
                    <div
                      v-if="r.kind === 'drawing' && drawingPreviewHtml(r)"
                      class="drawing-frame-lg w-36 rounded border border-gray-200 dark:border-gray-700"
                    >
                      <iframe :srcdoc="drawingThumbHtml(r)" sandbox="allow-scripts" loading="lazy" title="drawing-preview" />
                    </div>
                    <template v-else>
                      <span v-if="!r.prediction" class="text-gray-400">-</span>
                      <span v-else :class="matchTextClass(matchState(r))">
                        {{ r.prediction_name || r.prediction }}
                      </span>
                    </template>
                  </td>
                  <td class="py-2 pr-3 tabular-nums text-gray-700 dark:text-gray-300">
                    {{ r.probability == null ? '-' : `${Math.round(r.probability * 100)}%` }}
                  </td>
                  <td class="py-2 pr-3 tabular-nums text-gray-500 dark:text-gray-400">
                    {{ r.used_outputs }}/{{ r.total_outputs }}
                  </td>
                  <td class="py-2 pr-3 text-gray-500 dark:text-gray-400">{{ r.api_key_name || '-' }}</td>
                  <td class="py-2">
                    <button
                      class="text-xs text-indigo-600 hover:underline dark:text-indigo-400"
                      @click="toggleRecord(r.id)"
                    >
                      {{ expandedRecordId === r.id ? t('fingerprint.recordsCollapse') : t('fingerprint.recordsExpand') }}
                    </button>
                  </td>
                </tr>
                <tr v-if="expandedRecordId === r.id" class="border-b border-gray-100 dark:border-gray-800">
                  <td colspan="8" class="py-3">
                    <template v-if="r.kind === 'drawing'">
                      <div
                        v-if="drawingPreviewHtml(r)"
                        class="drawing-frame-lg w-full rounded border border-gray-200 dark:border-gray-700"
                      >
                        <iframe
                          :srcdoc="drawingFitHtml(drawingPreviewHtml(r))"
                          sandbox="allow-scripts"
                          title="drawing-preview-large"
                        />
                      </div>
                      <p class="mt-2 text-xs text-gray-400 dark:text-gray-500">
                        {{ t('fingerprint.promptLabel') }}: {{ r.result?.prompt }}
                      </p>
                    </template>
                    <div v-else-if="r.result?.results?.length" class="overflow-x-auto">
                      <table class="w-full text-xs">
                        <thead>
                          <tr class="text-left text-gray-400 dark:text-gray-500">
                            <th class="py-1 pr-3 font-medium">#</th>
                            <th class="py-1 pr-3 font-medium">{{ t('fingerprint.rankColModel') }}</th>
                            <th class="py-1 pr-3 font-medium">{{ t('fingerprint.rankColFamily') }}</th>
                            <th class="py-1 pr-3 font-medium">{{ t('fingerprint.rankColScore') }}</th>
                            <th class="py-1 font-medium">{{ t('fingerprint.rankColProb') }}</th>
                          </tr>
                        </thead>
                        <tbody>
                          <tr v-for="(row, i) in r.result.results.slice(0, 5)" :key="row.model">
                            <td class="py-1 pr-3 text-gray-400">{{ i + 1 }}</td>
                            <td class="py-1 pr-3 text-gray-700 dark:text-gray-300">
                              {{ row.display_name || row.model }}
                            </td>
                            <td class="py-1 pr-3 text-gray-500 dark:text-gray-400">
                              {{ row.family_name || row.family }}
                            </td>
                            <td class="py-1 pr-3 tabular-nums text-gray-700 dark:text-gray-300">
                              {{ row.score.toFixed(4) }}
                            </td>
                            <td class="py-1 tabular-nums text-gray-700 dark:text-gray-300">
                              {{ row.probability == null ? '-' : `${(row.probability * 100).toFixed(1)}%` }}
                            </td>
                          </tr>
                        </tbody>
                      </table>
                    </div>
                    <p v-else class="text-xs text-gray-400">{{ t('fingerprint.recordsNoRanking') }}</p>
                  </td>
                </tr>
              </template>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Select from '@/components/common/Select.vue'
import NeonGlyphs from '@/components/fingerprint/NeonGlyphs.vue'
import { keysAPI } from '@/api/keys'
import type { ApiKey } from '@/types'
import {
  fingerprintAPI,
  callChatCompletion,
  callChatCompletionStream,
  listGatewayModels,
  type FingerprintAnalysis,
  type FingerprintRecord,
  type FingerprintOverviewGroup
} from '@/api/fingerprint'

const { t } = useI18n()

// NeonGlyphs 霓虹字符配色（黑白灰系，与回复正文的素色基调一致）
const neonColors = ['#f5f5f5', '#d4d4d4', '#a3a3a3', '#737373', '#e5e5e5']

// 默认检测模型优先项（分组提供时优先选中，否则回退列表首个）
const PREFERRED_DEFAULT_MODEL = 'gpt-6.1-sol'

// 画图检测提示词：默认文案仅作兜底，实际以 /fingerprint/info 下发的
// 管理员可编辑版本为准（模板为空或接口失败时回退到这里）。
const DEFAULT_DRAWING_PROMPT = `请创建一个完整、独立运行的HTML文件，使用SVG绘制一只正在骑自行车的鹈鹕，并制作成二维动画。
要求鹈鹕和自行车都能清晰辨认，车轮持续转动，鹈鹕的双腿能够自然地踩动踏板，身体、车轮、踏板之间的运动关系合理协调。
所有代码都包含在同一个HTML文件中，不依赖外部图片或动画素材，打开浏览器即可直接查看动画效果。
输出要求：
- 只输出完整的 HTML 代码，不要用 Markdown 代码围栏包裹，不要附加任何解释说明。
- 鹈鹕需画出明显的翅膀并向前伸扶住车把，双脚踩在踏板上，喙与喉囊清晰可辨。
- 页面背景为白色，图形居中并完整可见。
- 动画必须使用 SVG 原生动画（<animate> / <animateTransform>）或 CSS @keyframes 实现，禁止使用 <script> 标签——页面在沙箱中运行，内联脚本会被安全策略拦截导致动画失效。
- 不引用任何外部图片、字体、脚本或其他资源。`

// DRAWING_PROMPT 当前生效的提示词（来自后端，管理员后台可编辑）。
const DRAWING_PROMPT = ref(DEFAULT_DRAWING_PROMPT)
// drawingPromptVersion 提示词版本号，0 表示内置兜底。
const drawingPromptVersion = ref(0)

// ---------- 状态 ----------
type Phase = 'idle' | 'running' | 'analyzing' | 'done'

interface SampleState {
  state: 'waiting' | 'running' | 'done' | 'failed'
  prompt: string
  expectedCount: number
  text: string
  error?: string
  expanded: boolean
  /** 首 token 延迟（毫秒），到达前为 null */
  ttftMs?: number | null
  /** 输出速度（tok/s，按字符数估算），完成后才有值 */
  tokPerSec?: number | null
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

// 检测记录
const records = ref<FingerprintRecord[]>([])
const recordsLoading = ref(false)
const expandedRecordId = ref<number | null>(null)

// 视图模式：指纹检测 / 画图检测
const mode = ref<'fingerprint' | 'drawing' | 'overview'>('fingerprint')

// 画图检测状态
const drawingPhase = ref<'idle' | 'running' | 'done'>('idle')
const drawingHtml = ref('')
const drawingRaw = ref('')
const drawingError = ref('')
const drawingShowCode = ref(false)
const drawingCopied = ref(false)
const drawingPromptExpanded = ref(false)
let drawingAbort: AbortController | null = null

// 全站检测记录（按分组聚合）
const overviewGroups = ref<FingerprintOverviewGroup[]>([])
const overviewLoading = ref(false)
interface OverviewTip {
  record: FingerprintRecord
  x: number
  /** y 锚点顶部（上方展示时气泡底边贴这里） */
  y: number
  /** y2 锚点底部（下方展示时气泡顶边贴这里） */
  y2: number
  pinned: boolean
  /** below 渲染后测量得出：锚点上方放不下时翻转到下方 */
  below: boolean
  /** align 渲染后测量得出：水平方向防溢出（默认居中） */
  align: 'center' | 'left' | 'right'
}
const overviewTip = ref<OverviewTip | null>(null)

// 检测完成提示：滚动到结果卡 + 光晕闪烁
const resultCardRef = ref<HTMLElement | null>(null)
const drawingPanelRef = ref<HTMLElement | null>(null)
let resultFlashTimer: ReturnType<typeof setTimeout> | null = null

// highlightResult 检测完成后滚动到结果区并短暂高亮，避免用户错过完成状态。
// 直接操作 DOM class + CSS 动画（响应式绑定存在渲染时序竞态，且 rAF 在后台页会被暂停）。
function highlightResult(kind: 'fingerprint' | 'drawing'): void {
  nextTick(() => {
    const el = kind === 'drawing' ? drawingPanelRef.value : resultCardRef.value
    if (!el) return
    el.scrollIntoView({ behavior: 'smooth', block: 'center' })
    el.classList.remove('result-flash-on')
    // 强制 reflow 以便重复检测时可重新触发动画
    void el.offsetWidth
    el.classList.add('result-flash-on')
    if (resultFlashTimer) clearTimeout(resultFlashTimer)
    resultFlashTimer = setTimeout(() => {
      el.classList.remove('result-flash-on')
    }, 2800)
  })
}

let abortController: AbortController | null = null

// ---------- 派生 ----------
const activeKey = computed(() => keys.value.find((k) => k.id === selectedKeyId.value) || null)
const canStart = computed(() => !!(selectedKeyId.value && selectedModel.value && phase.value === 'idle'))
const hasRanking = computed(
  () => !!analysis.value && (analysis.value.decision === 'scored' || analysis.value.decision === 'partial') && analysis.value.results.length > 0
)
const predictionMatches = computed(
  () =>
    !!analysis.value &&
    !!requestedModel.value &&
    normalizeModelId(analysis.value.prediction) === normalizeModelId(requestedModel.value)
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

function sampleStateText(state: SampleState['state']): string {
  switch (state) {
    case 'running':
      return t('fingerprint.sampleRunning')
    case 'done':
      return t('fingerprint.sampleDone')
    case 'failed':
      return t('fingerprint.sampleFailed')
    default:
      return t('fingerprint.sampleWaiting')
  }
}

// countNumbers 统计回复中落在 1~355 的整数个数（展示口径，最终判定以后端为准）。
function countNumbers(text: string): number {
  if (!text) return 0
  const matches = text.match(/\d+/g) || []
  let count = 0
  for (const m of matches) {
    const v = parseInt(m, 10)
    if (v >= 1 && v <= 355) count++
  }
  return count
}

// truncateToCount 截取到第 count 个有效数字为止，丢弃其后内容。
// 部分模型会陷入重复循环、持续输出远超要求的数字（实测要求 331 个却输出
// 3000+），超额部分既污染指纹分布又白白消耗额度，因此达标即截断。
function truncateToCount(text: string, count: number): string {
  if (!text || count <= 0) return text
  const re = /\d+/g
  let m: RegExpExecArray | null
  let seen = 0
  while ((m = re.exec(text)) !== null) {
    const v = parseInt(m[0], 10)
    if (v < 1 || v > 355) continue
    seen++
    if (seen >= count) return text.slice(0, m.index + m[0].length)
  }
  return text
}

// ---------- 提示词复制 ----------
const copiedIndex = ref<number | null>(null)
let copyTimer: ReturnType<typeof setTimeout> | null = null

async function copyPrompt(index: number, prompt: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(prompt)
    copiedIndex.value = index
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => {
      copiedIndex.value = null
    }, 1500)
  } catch {
    // 剪贴板不可用（非安全上下文等）时静默忽略
  }
}

// ---------- 数据加载 ----------
onMounted(async () => {
  fingerprintAPI
    .getInfo()
    .then((info) => {
      dataBuiltAt.value = info.built_at
      // 提示词以服务端下发的为准（管理员后台可编辑）；缺失时保留内置兜底
      if (info.drawing_prompt && info.drawing_prompt.trim()) {
        DRAWING_PROMPT.value = info.drawing_prompt
        drawingPromptVersion.value = info.drawing_prompt_version ?? 0
      }
    })
    .catch(() => {
      // 数据版本与提示词仅展示/兜底用途，加载失败不阻塞页面
    })

  // 预生成一轮挑战，进页面即可看到提示词并可按需换题
  loadChallenges().catch((err) => {
    console.error('preload challenges failed', err)
  })

  // 加载历史检测记录
  loadRecords().catch((err) => {
    console.error('load records failed', err)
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
    if (models.length) {
      // 默认优先选 gpt-6.1-sol（参考库主力模型），不可用时回退列表首个
      selectedModel.value = models.includes(PREFERRED_DEFAULT_MODEL) ? PREFERRED_DEFAULT_MODEL : models[0]
    }
    keyLoadError.value = ''
  } catch (err) {
    keyLoadError.value = t('fingerprint.loadModelsFailed')
    console.error('load gateway models failed', err)
  } finally {
    modelsLoading.value = false
  }
}

// ---------- 视图切换 / 画图检测 ----------
// switchMode 切换视图。检测在组件内后台继续（请求不随视图切换中断），
// 任何状态都允许自由切换，切回后进度与结果仍在。
function switchMode(next: 'fingerprint' | 'drawing' | 'overview'): void {
  mode.value = next
  if (next === 'overview') {
    loadOverview().catch((err) => console.error('load overview failed', err))
  }
}

const canDraw = computed(
  () => !!(selectedKeyId.value && selectedModel.value && drawingPhase.value !== 'running')
)

async function startDrawing(): Promise<void> {
  const key = activeKey.value
  const model = selectedModel.value
  if (!key?.key || !model) return
  drawingPhase.value = 'running'
  drawingHtml.value = ''
  drawingRaw.value = ''
  drawingError.value = ''
  drawingShowCode.value = false
  drawingAbort = new AbortController()
  try {
    // 画图输出篇幅大，max_tokens 拉满到 64000 防截断
    const text = await callChatCompletion(key.key, model, DRAWING_PROMPT.value, drawingAbort.signal, 64000)
    if (!drawingAbort) return
    drawingRaw.value = text
    const html = extractHtml(text)
    if (!html) {
      drawingError.value = t('fingerprint.drawingEmpty')
      drawingPhase.value = 'done'
      return
    }
    drawingHtml.value = html
    drawingPhase.value = 'done'
    highlightResult('drawing')
    fingerprintAPI
      .saveDrawingRecord({ model, api_key_id: key.id, api_key_name: key.name, prompt: DRAWING_PROMPT.value, output: html })
      .then(() => loadRecords())
      .catch((err) => console.error('save drawing record failed', err))
  } catch (err) {
    if (!drawingAbort) return
    const message = err instanceof Error ? err.message : String(err)
    drawingError.value = t('fingerprint.failed', { message })
    drawingPhase.value = 'done'
    highlightResult('drawing')
    // 失败同样落库（用于全站健康度判断）
    fingerprintAPI
      .saveDrawingRecord({ model, api_key_id: key.id, api_key_name: key.name, prompt: DRAWING_PROMPT.value, output: '', error: message })
      .then(() => loadRecords())
      .catch(() => {})
  }
}

function stopDrawing(): void {
  drawingAbort?.abort()
  drawingAbort = null
  drawingPhase.value = 'idle'
}

// extractHtml 从模型回复中提取可渲染的 HTML（剥掉可能的 markdown 围栏）。
function extractHtml(text: string): string {
  const fence = text.match(/`{3}(?:html)?\s*([\s\S]*?)`{3}/i)
  const body = (fence ? fence[1] : text).trim()
  if (!body) return ''
  const lower = body.toLowerCase()
  if (lower.includes('<html') || lower.includes('<svg') || lower.includes('<!doctype')) return body
  return ''
}

async function copyDrawingPrompt(): Promise<void> {
  try {
    await navigator.clipboard.writeText(DRAWING_PROMPT.value)
    drawingCopied.value = true
    setTimeout(() => {
      drawingCopied.value = false
    }, 1500)
  } catch {
    // 剪贴板不可用时静默忽略
  }
}

// ---------- 全站记录概览 ----------
async function loadOverview(): Promise<void> {
  overviewLoading.value = true
  try {
    overviewGroups.value = await fingerprintAPI.getOverview(120)
  } finally {
    overviewLoading.value = false
  }
}

// barClass 条带颜色：指纹按概率分级（>=98% 绿 / 95~98% 黄 / <95% 红），
// 画图按成败（成功绿 / 失败红），无结果灰。
function barClass(r: FingerprintRecord): string {
  if (r.kind === 'drawing') {
    return r.decision === 'done' ? 'bg-emerald-500' : 'bg-rose-500'
  }
  switch (matchState(r)) {
    case 'exact':
      return 'bg-emerald-500'
    case 'partial':
      return 'bg-sky-500'
    case 'mismatch':
      return 'bg-rose-500'
    default:
      return 'bg-gray-400 dark:bg-gray-600'
  }
}

// overviewOrder 组内记录按时间正序展示（左旧右新，像贡献图）。
function overviewOrder(records: FingerprintRecord[]): FingerprintRecord[] {
  return [...records].reverse()
}

// overviewRecent 按类型取最近 20 次（时间正序展示，左旧右新）。
function overviewRecent(records: FingerprintRecord[], kind: 'fingerprint' | 'drawing'): FingerprintRecord[] {
  const filtered = records.filter((r) => (kind === 'drawing' ? r.kind === 'drawing' : r.kind !== 'drawing'))
  return overviewOrder(filtered).slice(-20)
}

// overviewPrompts 取记录的检测入参提示词（指纹存于 result.prompts，画图存于 result.prompt）。
function overviewPrompt(r: FingerprintRecord): string {
  if (r.kind === 'drawing') return r.result?.prompt || ''
  const prompts = (r.result as { prompts?: string[] } | undefined)?.prompts
  return Array.isArray(prompts) && prompts.length ? prompts[0] : ''
}

// overviewTopResults 取前 n 个候选相似度。
function overviewTopResults(r: FingerprintRecord, n = 3): Array<{ model: string; score: number; probability: number | null }> {
  const results = r.result?.results
  if (!Array.isArray(results)) return []
  return results.slice(0, n)
}

// overviewStats 按类型统计成功率：指纹按模型匹配（一致/部分匹配）计成功，
// 画图按生成成功（decision=done）计成功。
// 统计范围与条带一致（最近 20 次），避免出现 21/21 这类超出展示条数的计数。
function overviewStats(records: FingerprintRecord[], kind: 'fingerprint' | 'drawing'): { ok: number; total: number } {
  const list = overviewRecent(records, kind)
  const ok = list.filter((r) => {
    if (kind === 'drawing') return r.decision === 'done'
    const st = matchState(r)
    return st === 'exact' || st === 'partial'
  }).length
  return { ok, total: list.length }
}

// scoreBarWidth 候选相似度条宽度（相对最高分百分比，最小 4% 保可见）。
function scoreBarWidth(score: number, list: Array<{ score: number }>): string {
  const max = Math.max(...list.map((x) => x.score), 0.0001)
  const pct = Math.max(4, Math.round((score / max) * 100))
  return pct + '%'
}

// showOverviewTip 打开气泡。气泡默认在锚点上方居中；渲染后实测尺寸，
// 上方放不下翻转到下方、左右溢出时改为贴边对齐，保证不超出视口。
function showOverviewTip(event: MouseEvent, r: FingerprintRecord, pinned = false): void {
  const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
  overviewTip.value = {
    record: r,
    x: rect.left + rect.width / 2,
    y: rect.top,
    y2: rect.bottom,
    pinned,
    below: false,
    align: 'center'
  }
  nextTick(() => {
    const tip = overviewTip.value
    if (!tip) return
    // data-test="overview-tip" 是气泡外层定位容器
    const el = document.querySelector('[data-test="overview-tip"]') as HTMLElement | null
    if (!el) return
    const vw = window.innerWidth
    const vh = window.innerHeight
    const w = el.offsetWidth
    const h = el.offsetHeight
    // 纵向：默认在锚点上方（底边贴锚点留 8px 间隙）；放不下翻到下方，
    // 下方也放不下则锚定视口顶部之下
    if (tip.y - h < 8) {
      tip.below = tip.y + h < vh - 8
    }
    // 横向：居中后若溢出视口，改为贴左/贴右对齐
    const half = w / 2
    if (tip.x - half < 8) tip.align = 'left'
    else if (tip.x + half > vw - 8) tip.align = 'right'
  })
}

function hideOverviewTip(): void {
  if (overviewTip.value && !overviewTip.value.pinned) overviewTip.value = null
}

function toggleOverviewPin(event: MouseEvent, r: FingerprintRecord): void {
  const current = overviewTip.value
  if (current && current.pinned && current.record.id === r.id) {
    overviewTip.value = null
    return
  }
  showOverviewTip(event, r, true)
}

function overviewProbability(r: FingerprintRecord): string {
  return r.probability == null ? '-' : `${Math.round(r.probability * 100)}%`
}

// ---------- 检测记录 ----------
async function loadRecords(): Promise<void> {
  recordsLoading.value = true
  try {
    records.value = await fingerprintAPI.getRecords(20)
  } finally {
    recordsLoading.value = false
  }
}

function toggleRecord(id: number): void {
  expandedRecordId.value = expandedRecordId.value === id ? null : id
}

function formatRecordTime(iso: string): string {
  if (!iso) return '-'
  const d = new Date(iso)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

// matchState 判定请求模型与检测结果的三态关系：
// exact（完全一致）/ partial（结果名包含请求模型，如合并候选 gpt-6-astra/6.1-sol）
// / mismatch（不一致）/ none（无结果）。
type MatchState = 'exact' | 'partial' | 'mismatch' | 'none'

// normalizeModelId 模型名归一化：小写并统一版本分隔符（. 与 - 等价）。
// claude-haiku-5.5 与 claude-haiku-5-5 是同一模型的两种命名写法，
// 参考库与各厂商命名习惯不同，比较前先归一化避免误判不一致。
function normalizeModelId(name: string): string {
  return name.toLowerCase().replace(/\./g, '-')
}

// stripModelPrefix 去掉常见厂商名前缀，便于比较合并候选名
// （如 gpt-6-astra/6.1-sol 与 gpt-6.1-sol 前半段不同但共享 6.1-sol）。
function stripModelPrefix(name: string): string {
  return name.toLowerCase().replace(/^(gpt|claude|gemini|grok|deepseek|qwen|glm|kimi)-/, '')
}

function matchState(r: FingerprintRecord): MatchState {
  if (!r.prediction) return 'none'
  // 展示名（prediction_name）可能带合并候选后缀，如 gpt-6-astra/6.1-sol，
  // 部分匹配判断优先用展示名；裸 id 用于精确匹配。
  // 精确与部分匹配均在归一化后进行（统一版本分隔符）。
  const predId = normalizeModelId(r.prediction)
  const predName = normalizeModelId(r.prediction_name || r.prediction)
  const model = normalizeModelId(r.model)
  if (predId === model || predName === model) return 'exact'
  const predBase = stripModelPrefix(predName)
  const modelBase = stripModelPrefix(model)
  if (predBase.includes(modelBase) || modelBase.includes(predBase)) return 'partial'
  return 'mismatch'
}

function matchBadgeClass(state: MatchState): string {
  switch (state) {
    case 'exact':
      return 'bg-emerald-100 text-emerald-600 dark:bg-emerald-900/40 dark:text-emerald-400'
    case 'partial':
      return 'bg-sky-100 text-sky-600 dark:bg-sky-900/40 dark:text-sky-400'
    default:
      return 'bg-rose-100 text-rose-600 dark:bg-rose-900/40 dark:text-rose-400'
  }
}

function matchTextClass(state: MatchState): string {
  switch (state) {
    case 'exact':
      return 'text-emerald-600 dark:text-emerald-400'
    case 'partial':
      return 'text-sky-600 dark:text-sky-400'
    default:
      return 'text-rose-500 dark:text-rose-400'
  }
}

function matchText(state: MatchState): string {
  if (state === 'exact') return t('fingerprint.matchYes')
  if (state === 'partial') return t('fingerprint.matchPartial')
  return t('fingerprint.matchNo')
}

// drawingPreviewHtml 取画图记录的 HTML 源码（用于详情大图渲染）
function drawingPreviewHtml(r: FingerprintRecord): string {
  const html = r.result?.html
  return typeof html === 'string' ? html : ''
}

// cspNonce 读取当前页面的 CSP nonce。
//
// 站点 CSP 用 nonce 白名单（script-src 'self' 'nonce-xxx' ...），srcdoc iframe
// 继承父文档 CSP，模型产出的内联 <script> 默认会被拦截——表现为画面能渲染但
// 动画静止。把父页面 nonce 注入 iframe 内脚本即可放行；iframe 带 sandbox
// （allow-scripts 但无 allow-same-origin），脚本无法访问父页面 DOM/cookie，
// 安全边界不变。
function cspNonce(): string {
  const el = document.querySelector('script[nonce]') as HTMLScriptElement | null
  // nonce 属性在 DOM 里被浏览器隐藏，只能通过 .nonce property 读取
  return el?.nonce || ''
}

// withScriptNonce 给 HTML 中所有内联 <script> 注入当前页面 nonce。
function withScriptNonce(html: string): string {
  const nonce = cspNonce()
  if (!nonce) return html
  return html.replace(/<script(?![^>]*\bnonce=)/gi, `<script nonce="${nonce}"`)
}

// drawingFitHtml 注入自适应样式，把模型生成的 HTML 适配到 iframe 尺寸。
//
// 各模型产出的画图 HTML 布局写法差异极大（grid + min-height:100vh、
// width:min(94vw,850px)、width:min(100vw,100vh*1.25) 等）。仅覆盖 svg 宽高不够：
// body 若是 display:grid + place-items:center，svg 的 height:100% 会因百分比
// 高度循环引用退化为 auto，按 viewBox 比例算出远超 iframe 的高度，被 overflow
// 裁掉（缩略图里只剩局部）。
//
// 因此同时压掉容器的 padding / min-height / grid，让 svg 直接撑满 iframe；
// SVG 的 preserveAspectRatio 默认等比居中，不会拉伸变形。
function drawingFitHtml(html: string): string {
  if (!html) return ''
  const style =
    '<style>' +
    'html,body{margin:0!important;padding:0!important;width:100%!important;height:100%!important;' +
    'min-height:0!important;max-height:100%!important;overflow:hidden!important;background:#fff!important;' +
    'display:block!important;}' +
    'svg,canvas,img{display:block!important;width:100%!important;height:100%!important;' +
    'max-width:100%!important;max-height:100%!important;object-fit:contain!important;}' +
    '</style>'
  const source = withScriptNonce(html)
  if (source.toLowerCase().includes('</head>')) return source.replace(/<\/head>/i, style + '</head>')
  return style + source
}

// drawingThumbHtml 缩略图专用（同 drawingFitHtml，保留函数名供模板调用）。
function drawingThumbHtml(r: FingerprintRecord): string {
  return drawingFitHtml(drawingPreviewHtml(r))
}

// ---------- 挑战准备 ----------
// loadChallenges 生成一轮新挑战并铺到三张样本卡（预生成，供用户先看/换题）。
async function loadChallenges(): Promise<void> {
  const challenges = await fingerprintAPI.getChallenges(3)
  samples.value = challenges.map((c) => ({
    state: 'waiting' as const,
    prompt: c.prompt,
    expectedCount: c.expected_count,
    text: '',
    expanded: false
  }))
}

// refreshSample 换一条提示词（仅待检测时可用，随机语言与期望个数都会变化）。
async function refreshSample(index: number): Promise<void> {
  if (phase.value !== 'idle') return
  try {
    const [challenge] = await fingerprintAPI.getChallenges(1)
    if (!challenge) return
    samples.value[index] = {
      state: 'waiting',
      prompt: challenge.prompt,
      expectedCount: challenge.expected_count,
      text: '',
      expanded: false
    }
  } catch (err) {
    console.error('refresh challenge failed', err)
  }
}

// ---------- 检测流程 ----------
async function startDetection(): Promise<void> {
  const key = activeKey.value
  const model = selectedModel.value
  if (!key?.key || !model) return

  // 保留当前展示的提示词；若尚未生成（预生成失败）先补一轮
  if (samples.value.length !== 3 || samples.value.some((s) => !s.prompt)) {
    try {
      await loadChallenges()
    } catch (err) {
      const message = err instanceof Error ? err.message : String(err)
      fatalError.value = t('fingerprint.failed', { message })
      return
    }
  }

  abortController = new AbortController()
  requestedModel.value = model
  analysis.value = null
  fatalError.value = ''
  // 状态复位，提示词保留（用户看过的题就是真正要跑的题）
  samples.value = samples.value.map((s) => ({
    ...s,
    state: 'waiting' as const,
    text: '',
    error: undefined,
    expanded: false
  }))
  const challenges = samples.value.map((s) => ({ prompt: s.prompt, expected_count: s.expectedCount }))
  phase.value = 'running'

  try {
    // 3 条挑战并行直调网关（用户密钥计费）
    // 每条独立 AbortController：达到要求数字个数后单独截断，不影响其它样本；
    // 主 abortController 中止（用户点停止）时级联取消全部。
    const mainSignal = abortController.signal
    const replies = await Promise.allSettled(
      challenges.map((challenge, i) => {
        samples.value[i].state = 'running'
        const startedAt = performance.now()
        const ctrl = new AbortController()
        const onMainAbort = () => ctrl.abort()
        mainSignal.addEventListener('abort', onMainAbort)
        // latest 保存最后一次流式文本：主动截断时 abort 会让 fetch 抛错，
        // 需要用它作为最终文本
        let latest = ''
        let truncated = false
        // finalize 统一收尾：主动截断时按 expected_count 裁剪多余数字
        const finalize = (text: string) => {
          const out = truncated ? truncateToCount(text, challenge.expected_count) : text
          const elapsed = performance.now() - startedAt
          const generatedMs = elapsed - (samples.value[i].ttftMs ?? 0)
          const estTokens = Math.round(out.length / 2.5)
          const tokPerSec = generatedMs > 200 && estTokens > 0 ? estTokens / (generatedMs / 1000) : null
          samples.value[i] = {
            ...samples.value[i],
            state: 'done',
            text: out,
            tokPerSec
          }
          return { text: out, expected_count: challenge.expected_count }
        }
        return callChatCompletionStream(
          key.key,
          model,
          challenge.prompt,
          ctrl.signal,
          32000,
          (partial) => {
            latest = partial
            // 流式进度：实时展示已接收的数字；首个 chunk 记录首字时间
            const ttft = samples.value[i].ttftMs ?? performance.now() - startedAt
            samples.value[i] = { ...samples.value[i], state: 'running', text: partial, ttftMs: ttft }
            // 达到要求的数字个数即主动截断，避免模型复读时持续输出烧额度
            if (!truncated && countNumbers(partial) >= challenge.expected_count) {
              truncated = true
              ctrl.abort()
            }
          }
        ).then((result) => {
          return finalize(result.text)
        }).catch((err: unknown) => {
          // 主动截断导致的 abort 视为成功完成（主流程未中止时）
          if (truncated && !mainSignal.aborted) {
            return finalize(latest)
          }
          const message = err instanceof Error ? err.message : String(err)
          samples.value[i] = { ...samples.value[i], state: 'failed', error: message }
          throw err
        }).finally(() => {
          mainSignal.removeEventListener('abort', onMainAbort)
        })
      })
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
    const result = await fingerprintAPI.analyze(model, outputs, { id: key.id, name: key.name }, challenges.map((c) => c.prompt))
    if (!abortController) return // 检测中用户已停止，丢弃结果
    analysis.value = result
    phase.value = 'done'
    highlightResult('fingerprint')
    // 记录已由后端保存，刷新列表
    loadRecords().catch(() => {})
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
  // 保留提示词，恢复为待检测态
  samples.value = samples.value.map((s) => ({
    ...s,
    state: 'waiting' as const,
    text: '',
    error: undefined
  }))
  analysis.value = null
  fatalError.value = ''
}

function reset(): void {
  abortController?.abort()
  abortController = null
  phase.value = 'idle'
  analysis.value = null
  fatalError.value = ''
  samples.value = []
  // 新一轮检测换一批新挑战
  loadChallenges().catch((err) => {
    console.error('load challenges failed', err)
  })
}
</script>

<style scoped>
/* 回复区的方格纹理底（对齐 lm.ikale.io 的占位观感） */
.bg-checker {
  background-image:
    linear-gradient(
      45deg,
      rgba(148, 163, 184, 0.12) 25%,
      transparent 25%,
      transparent 75%,
      rgba(148, 163, 184, 0.12) 75%
    ),
    linear-gradient(
      45deg,
      rgba(148, 163, 184, 0.12) 25%,
      transparent 25%,
      transparent 75%,
      rgba(148, 163, 184, 0.12) 75%
    );
  background-size: 8px 8px;
  background-position: 0 0, 4px 4px;
}

/* 检测完成高亮：紫色光晕闪烁两轮 */
.result-flash-on {
  animation: resultFlash 1.3s ease-in-out 2;
}

@keyframes resultFlash {
  0%,
  100% {
    box-shadow: 0 0 0 0 rgba(139, 92, 246, 0);
  }
  50% {
    box-shadow:
      0 0 0 4px rgba(139, 92, 246, 0.6),
      0 0 40px rgba(139, 92, 246, 0.35);
  }
}

/* 取样中文字：白色光晕，压住流动字符底 */
.neon-loading-text {
  text-shadow:
    0 0 8px rgba(255, 255, 255, 0.9),
    0 0 20px rgba(229, 231, 235, 0.55);
}

/*
 * 画图结果容器（气泡缩略图、记录列表缩略图、绘制结果、记录展开大图通用）。
 *
 * 按标准桌面视口 1280x800 渲染 iframe，容器用 aspect-ratio: 16/10 与视口
 * 比例对齐，再通过容器查询单位按容器宽度等比缩放（calc(100cqw / 1280px)）。
 * 这样模型产出的页面（含大标题/说明文字的完整页面，或纯 SVG 图形）都能
 * 完整可见、按原始比例展示，既不留大片空白，也不会切掉上下内容。
 */
.drawing-frame-lg {
  container-type: inline-size;
  position: relative;
  overflow: hidden;
  aspect-ratio: 16 / 10;
  background: #fff;
}
.drawing-frame-lg > iframe {
  position: absolute;
  top: 0;
  left: 0;
  width: 1280px;
  height: 800px;
  border: 0;
  transform-origin: top left;
  transform: scale(calc(100cqw / 1280px));
}
</style>

<script setup lang="ts">
import type { FormRules } from 'naive-ui';

defineOptions({
  name: 'AIConfig'
});

type EmbeddingConfig = {
  api_key: string;
  base_url: string;
  model: string;
  dimensions: number;
};

type LLMGenerationConfig = {
  temperature: number;
  top_p: number;
  max_tokens: number;
};

type LLMPromptConfig = {
  rules: string;
  ref_start: string;
  ref_end: string;
  no_result_text: string;
};

type LLMConfig = {
  api_key: string;
  base_url: string;
  model: string;
  generation: LLMGenerationConfig;
  prompt: LLMPromptConfig;
};

type AIModelConfig = {
  embedding: EmbeddingConfig;
  llm: LLMConfig;
};

const defaultModel: AIModelConfig = {
  embedding: {
    api_key: '',
    base_url: 'https://dashscope.aliyuncs.com/compatible-mode/v1',
    model: 'text-embedding-v4',
    dimensions: 2048
  },
  llm: {
    api_key: '',
    base_url: 'https://api.deepseek.com/v1',
    model: 'deepseek-chat',
    generation: {
      temperature: 0.3,
      top_p: 0.9,
      max_tokens: 2000
    },
    prompt: {
      rules: '',
      ref_start: '<<REF>>',
      ref_end: '<<END>>',
      no_result_text: '（本轮无检索结果）'
    }
  }
};

function cloneModel(model: AIModelConfig) {
  return JSON.parse(JSON.stringify(model)) as AIModelConfig;
}

function mergeModel(data?: Partial<AIModelConfig>): AIModelConfig {
  return {
    embedding: {
      ...defaultModel.embedding,
      ...(data?.embedding || {})
    },
    llm: {
      ...defaultModel.llm,
      ...(data?.llm || {}),
      generation: {
        ...defaultModel.llm.generation,
        ...(data?.llm?.generation || {})
      },
      prompt: {
        ...defaultModel.llm.prompt,
        ...(data?.llm?.prompt || {})
      }
    }
  };
}

const loading = ref(false);
const saving = ref(false);
const model = ref<AIModelConfig>(cloneModel(defaultModel));
const { formRef, validate, restoreValidation } = useNaiveForm();

const rules: FormRules = {
  'embedding.base_url': { required: true, message: '请输入 Embedding Base URL', trigger: 'blur' },
  'embedding.model': { required: true, message: '请输入 Embedding 模型', trigger: 'blur' },
  'embedding.dimensions': { required: true, type: 'number', message: '请输入向量维度', trigger: 'blur' },
  'llm.base_url': { required: true, message: '请输入 LLM Base URL', trigger: 'blur' },
  'llm.model': { required: true, message: '请输入 LLM 模型', trigger: 'blur' }
};

const embeddingReady = computed(() => Boolean(model.value.embedding.api_key));
const llmReady = computed(() => Boolean(model.value.llm.api_key));

async function loadConfig() {
  loading.value = true;
  const { error, data } = await request<AIModelConfig>({
    url: '/admin/ai-config'
  });
  if (!error) {
    model.value = mergeModel(data);
    restoreValidation();
  }
  loading.value = false;
}

async function saveConfig() {
  await validate();
  saving.value = true;
  const { error, data } = await request<AIModelConfig>({
    url: '/admin/ai-config',
    method: 'PUT',
    data: model.value
  });
  if (!error) {
    model.value = mergeModel(data);
    window.$message?.success('保存成功');
  }
  saving.value = false;
}

function resetLocal() {
  model.value = cloneModel(defaultModel);
  restoreValidation();
}

onMounted(loadConfig);
</script>

<template>
  <NSpin :show="loading">
    <div class="mx-auto max-w-1180px p-16px">
      <NForm ref="formRef" :model="model" :rules="rules" label-placement="top">
        <div class="grid grid-cols-1 gap-16px xl:grid-cols-2">
          <NCard title="Embedding" :bordered="false" class="card-wrapper">
            <template #header-extra>
              <NTag :type="embeddingReady ? 'success' : 'warning'" size="small">
                {{ embeddingReady ? '已填写' : '未填写' }}
              </NTag>
            </template>

            <NFormItem label="API Key" path="embedding.api_key">
              <NInput
                v-model:value="model.embedding.api_key"
                type="password"
                show-password-on="click"
                clearable
                placeholder="请输入 Embedding API Key"
              />
            </NFormItem>
            <NFormItem label="Base URL" path="embedding.base_url">
              <NInput v-model:value="model.embedding.base_url" clearable placeholder="请输入 Embedding Base URL" />
            </NFormItem>
            <NFormItem label="模型" path="embedding.model">
              <NInput v-model:value="model.embedding.model" clearable placeholder="请输入 Embedding 模型" />
            </NFormItem>
            <NFormItem label="向量维度" path="embedding.dimensions">
              <NInputNumber
                v-model:value="model.embedding.dimensions"
                class="w-full"
                :min="1"
                :step="128"
                :precision="0"
              />
            </NFormItem>
          </NCard>

          <NCard title="LLM" :bordered="false" class="card-wrapper">
            <template #header-extra>
              <NTag :type="llmReady ? 'success' : 'warning'" size="small">
                {{ llmReady ? '已填写' : '未填写' }}
              </NTag>
            </template>

            <NFormItem label="API Key" path="llm.api_key">
              <NInput
                v-model:value="model.llm.api_key"
                type="password"
                show-password-on="click"
                clearable
                placeholder="请输入 LLM API Key"
              />
            </NFormItem>
            <NFormItem label="Base URL" path="llm.base_url">
              <NInput v-model:value="model.llm.base_url" clearable placeholder="请输入 LLM Base URL" />
            </NFormItem>
            <NFormItem label="模型" path="llm.model">
              <NInput v-model:value="model.llm.model" clearable placeholder="请输入 LLM 模型" />
            </NFormItem>
            <div class="grid grid-cols-1 gap-12px md:grid-cols-3">
              <NFormItem label="Temperature" path="llm.generation.temperature">
                <NInputNumber
                  v-model:value="model.llm.generation.temperature"
                  class="w-full"
                  :min="0"
                  :max="2"
                  :step="0.1"
                />
              </NFormItem>
              <NFormItem label="Top P" path="llm.generation.top_p">
                <NInputNumber
                  v-model:value="model.llm.generation.top_p"
                  class="w-full"
                  :min="0"
                  :max="1"
                  :step="0.05"
                />
              </NFormItem>
              <NFormItem label="Max Tokens" path="llm.generation.max_tokens">
                <NInputNumber
                  v-model:value="model.llm.generation.max_tokens"
                  class="w-full"
                  :min="0"
                  :step="100"
                  :precision="0"
                />
              </NFormItem>
            </div>
          </NCard>
        </div>

        <NCard title="Prompt" :bordered="false" class="card-wrapper mt-16px">
          <NFormItem label="系统规则" path="llm.prompt.rules">
            <NInput
              v-model:value="model.llm.prompt.rules"
              type="textarea"
              placeholder="请输入系统规则"
              :autosize="{ minRows: 5, maxRows: 12 }"
            />
          </NFormItem>
          <div class="grid grid-cols-1 gap-12px md:grid-cols-3">
            <NFormItem label="Ref Start" path="llm.prompt.ref_start">
              <NInput v-model:value="model.llm.prompt.ref_start" clearable />
            </NFormItem>
            <NFormItem label="Ref End" path="llm.prompt.ref_end">
              <NInput v-model:value="model.llm.prompt.ref_end" clearable />
            </NFormItem>
            <NFormItem label="无结果文本" path="llm.prompt.no_result_text">
              <NInput v-model:value="model.llm.prompt.no_result_text" clearable />
            </NFormItem>
          </div>
        </NCard>

        <div class="mt-16px flex justify-end gap-12px">
          <NButton @click="loadConfig">
            <template #icon>
              <icon-ic-round-refresh class="text-icon" />
            </template>
            刷新
          </NButton>
          <NButton @click="resetLocal">
            <template #icon>
              <icon-ic-round-restart-alt class="text-icon" />
            </template>
            默认值
          </NButton>
          <NButton type="primary" :loading="saving" @click="saveConfig">
            <template #icon>
              <icon-ic-round-save class="text-icon" />
            </template>
            保存
          </NButton>
        </div>
      </NForm>
    </div>
  </NSpin>
</template>

<style scoped></style>

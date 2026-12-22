<script setup lang="ts">
import { computed, ref } from "vue";
import {
  Plus,
  Trash2,
  SlidersHorizontal,
  Check,
  ShieldAlert,
} from "@lucide/vue";
import type { Edit, Node, Tunnel } from "../../api/client";
import { fields } from "../../schema/generated";
import { addressIssue } from "../../schema/validate";
import SourceTag from "../../shared/SourceTag.vue";

const props = defineProps<{
  tunnel: Tunnel;
  nodes: Node[];
  revision: number;
  disabled: boolean;
  siblings: string[];
}>();
const emit = defineEmits<{ save: [edit: Edit] }>();
const visibleFields = computed(() =>
  fields.filter(
    (field) =>
      field.when.mode === "any" || field.when.mode === props.tunnel.mode,
  ),
);
const candidates = computed(() => {
  const ids = new Set(props.tunnel.candidates);
  return props.nodes.filter((n) => ids.has(n.id));
});
const addresses = ref([...props.tunnel.addresses]);
const selected = ref(props.tunnel.locked ? "" : props.tunnel.nodeId);
const issue = ref("");
function reset() {
  addresses.value = [...props.tunnel.addresses];
  selected.value = props.tunnel.locked ? "" : props.tunnel.nodeId;
  issue.value = "";
}
function save() {
  issue.value = addressIssue(addresses.value);
  if (issue.value) return;
  if (props.tunnel.locked && !selected.value) {
    issue.value = "请手动选择有效节点后再验证恢复";
    return;
  }
  const edit: Edit = { revision: props.revision, addresses: addresses.value };
  if (
    props.tunnel.mode === "fixed" &&
    (props.tunnel.locked || props.tunnel.nodeId !== selected.value)
  )
    edit.nodeId = selected.value;
  emit("save", edit);
}
</script>
<template>
  <section class="card">
    <div class="bar">
      <h2>
        <SlidersHorizontal :size="17" />接口配置
        <span class="badge">{{ tunnel.logical }}</span>
      </h2>
      <code>{{ tunnel.id }}</code>
    </div>
    <form @submit.prevent="save">
      <div v-if="tunnel.locked" class="alert bad">
        <ShieldAlert :size="18" />已停用 · 等待手动选择。原节点为订阅
        {{ tunnel.nodeSource }} 的 {{ tunnel.nodeLabel }}，重现后仍需重选。
      </div>
      <div class="facts">
        <span>绑定来源</span
        ><SourceTag v-for="id in tunnel.sources" :key="id" :source="id" /><span
          >候选节点</span
        ><b>{{ candidates.length }}</b>
      </div>
      <template v-for="field in visibleFields" :key="field.key">
        <fieldset v-if="field.widget === 'node-reference'">
          <label :for="field.key">{{ field.label }}</label>
          <select
            :id="field.key"
            v-model="selected"
            :disabled="disabled"
            @change="issue = ''"
          >
            <option value="" disabled>选择节点以恢复此出口</option>
            <option v-for="n in candidates" :key="n.id" :value="n.id">
              订阅 {{ n.source }} · {{ n.name }} · {{ n.id.slice(-6) }}
            </option>
          </select>
          <small>{{ field.help }}</small>
        </fieldset>
        <fieldset v-else-if="field.widget === 'cidr-list'">
          <div class="line">
            <label :for="field.key + '0'"
              >{{ field.label }} <span class="muted">/ CIDR</span></label
            >
            <button
              class="text"
              type="button"
              :disabled="disabled || addresses.length >= field.maxItems"
              @click="addresses.push('')"
            >
              <Plus :size="15" />添加地址
            </button>
          </div>
          <div v-for="(_, i) in addresses" :key="i" class="line address">
            <input
              :id="field.key + i"
              v-model.trim="addresses[i]"
              :aria-label="'IPv4 地址 ' + (i + 1)"
              :disabled="disabled"
              placeholder="172.19.1.1/30"
              spellcheck="false"
              @input="issue = ''"
            />
            <button
              class="icon"
              type="button"
              :aria-label="'移除地址 ' + (i + 1)"
              :disabled="disabled || addresses.length <= field.minItems"
              @click="
                addresses.splice(i, 1);
                issue = '';
              "
            >
              <Trash2 :size="16" />
            </button>
          </div>
          <small>{{ field.help }}</small>
        </fieldset>
      </template>
      <fieldset v-if="tunnel.mode === 'dynamic'">
        <legend>动态筛选 · 名称包含「{{ tunnel.filter }}」</legend>
        <div class="nodes">
          <span v-for="n in candidates" :key="n.id"
            ><SourceTag :source="n.source" />{{ n.name }}</span
          ><span v-if="!candidates.length">无匹配节点，计划拒绝转发</span>
        </div>
      </fieldset>
      <div v-if="issue" role="alert" class="alert bad">{{ issue }}</div>
      <div class="validation">
        <span>配置校验 <b>已通过</b></span
        ><span
          >模拟内核
          <b>{{ tunnel.simulatedReject ? "拒绝" : "未拒绝" }}</b></span
        ><span
          >模拟限制 <b>{{ tunnel.guarded ? "保持" : "无" }}</b></span
        >
      </div>
      <small
        >显示已保存配置的校验结果。重载可能影响同进程的
        {{ siblings.join("、") }}。</small
      >
      <div class="actions">
        <button type="button" :disabled="disabled" @click="reset">重置</button>
        <button class="primary" :disabled="disabled">
          <Check :size="16" />{{
            tunnel.locked ? "重选并模拟验证" : "保存并模拟应用"
          }}
        </button>
      </div>
    </form>
  </section>
</template>

<script setup lang="ts" generic="T extends { id: string }">
import { ArrowDownUp } from '@lucide/vue'
export type Column = { key: string; label: string; align?: 'right'; width?: number }
const props = defineProps<{
  columns: Column[]
  rows: T[]
  clickable?: boolean
  minWidth?: number
  rowClass?: (row: T) => string
}>()
const emit = defineEmits<{ row: [T] }>()
const cls = (c: Column) => [
  c.align === 'right' ? 'align-right' : '',
  c.key === 'action' ? 'table-action' : '',
]
const pick = (r: T) =>
  props.rowClass?.(r) ?? ((r as { status?: string }).status === 'Gagal' ? 'row-failed' : '')
</script>
<template>
  <div class="table-scroll">
    <table :style="minWidth ? { minWidth: minWidth + 'px' } : undefined">
      <colgroup>
        <col
          v-for="c in columns"
          :key="c.key"
          :style="c.width ? { width: c.width + 'px' } : undefined"
        />
      </colgroup>
      <thead>
        <tr>
          <th v-for="c in columns" :key="c.key" :class="cls(c)">
            <span
              >{{ c.label }}<ArrowDownUp v-if="c.key !== 'action' && c.label" :size="12"
            /></span>
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-if="!rows.length" class="empty-row">
          <td :colspan="columns.length">Tidak ada data yang cocok dengan filter.</td>
        </tr>
        <tr
          v-for="r in rows"
          :key="r.id"
          :class="[clickable ? 'clickable' : '', pick(r)]"
          :tabindex="clickable ? 0 : undefined"
          @click="clickable && emit('row', r)"
          @keydown.enter.prevent="clickable && emit('row', r)"
          @keydown.space.prevent="clickable && emit('row', r)"
        >
          <td v-for="c in columns" :key="c.key" :class="cls(c)">
            <div class="cell-content">
              <slot :name="'cell-' + c.key" :row="r">{{ (r as any)[c.key] }}</slot>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

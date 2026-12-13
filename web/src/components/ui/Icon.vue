<script setup lang="ts">
import { computed } from 'vue'

export type IconName =
  | 'close'
  | 'folder'
  | 'file'
  | 'pencil'
  | 'plus'
  | 'trash'
  | 'copy'
  | 'download'
  | 'home'
  | 'list'
  | 'chevron-down'
  | 'user'
  | 'lock'
  | 'clock'
  | 'branch'
  | 'menu'
  | 'upload'
  | 'check'
  | 'move'
  | 'arrow-up'

const props = withDefaults(defineProps<{ name: IconName; size?: number }>(), { size: 16 })

const paths: Record<IconName, string> = {
  close: 'M6 6l12 12M18 6L6 18',
  folder: 'M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z',
  file: 'M7 3h7l5 5v13H7zM14 3v5h5',
  pencil: 'M4 20l4-1 11-11-3-3L5 16zM14 7l3 3',
  plus: 'M12 5v14M5 12h14',
  trash: 'M5 7h14M10 7V4h4v3M7 7l1 13h8l1-13M10 11v6M14 11v6',
  copy: 'M9 9h10v11H9zM5 15V4h10',
  download: 'M12 4v11M7 11l5 5 5-5M5 20h14',
  home: 'M4 11l8-7 8 7M6 10v10h12V10',
  list: 'M8 6h12M8 12h12M8 18h12M4 6h.01M4 12h.01M4 18h.01',
  'chevron-down': 'M6 9l6 6 6-6',
  user: 'M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM4 21a8 8 0 0 1 16 0',
  lock: 'M6 11h12v10H6zM8 11V8a4 4 0 0 1 8 0v3',
  clock: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM12 7v5l3 2',
  branch: 'M6 4v12M6 16a2 2 0 1 0 0 4 2 2 0 0 0 0-4zM18 8a2 2 0 1 0 0-4 2 2 0 0 0 0 4zM18 8c0 5-12 3-12 8',
  menu: 'M4 6h16M4 12h16M4 18h16',
  upload: 'M12 16V5M7 9l5-5 5 5M5 20h14',
  check: 'M5 12l5 5 9-10',
  move: 'M5 12h14M13 6l6 6-6 6',
  'arrow-up': 'M12 19V5M6 11l6-6 6 6',
}

const d = computed(() => paths[props.name])
</script>

<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.75"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
    class="inline-block shrink-0"
  >
    <path :d="d" />
  </svg>
</template>

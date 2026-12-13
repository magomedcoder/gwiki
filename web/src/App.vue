<script setup lang="ts">
import { RouterView } from 'vue-router'
import { useRouteSeo } from '@/composables/useRouteSeo'

useRouteSeo()
</script>

<template>
  <RouterView />
</template>

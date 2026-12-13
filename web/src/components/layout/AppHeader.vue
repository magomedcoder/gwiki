<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useAuth } from '@/composables/useAuth'
import { useBranches } from '@/composables/useBranches'
import { useCurrentBranch } from '@/composables/useCurrentBranch'
import { useSite } from '@/composables/useSite'
import { invalidatePages } from '@/composables/usePages'
import { editPath, filesPath, pagePath } from '@/lib/wikiPath'
import Icon from '@/components/ui/Icon.vue'

const route = useRoute()
const router = useRouter()
const site = useSite()
const { user, isAuthenticated, isAdmin, logout } = useAuth()
const { reset } = useBranches()
const branch = useCurrentBranch()
const menu = ref<HTMLDetailsElement | null>(null)

function closeMenu() {
  if (menu.value) {
    menu.value.open = false
  }
}

function onDocClick(ev: MouseEvent) {
  if (menu.value?.open && !menu.value.contains(ev.target as Node)) {
    closeMenu()
  }
}

async function signOut() {
  closeMenu()
  await logout()
  reset()
  invalidatePages()
  await router.push({ name: 'login' })
}

watch(() => route.fullPath, closeMenu)
onMounted(() => document.addEventListener('click', onDocClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocClick))
</script>

<template>
  <header class="border-b border-wiki-line bg-wiki-bg print:hidden">
    <div class="mx-auto flex max-w-screen-2xl flex-wrap items-center gap-x-4 gap-y-2 px-4 py-2">
      <RouterLink :to="pagePath(branch, '')" class="font-serif text-xl text-wiki-ink no-underline">
        {{ site.name.value }}
      </RouterLink>

      <nav class="flex flex-1 flex-wrap items-center gap-1 text-sm" :aria-label="$t('nav.menu')">
        <RouterLink v-if="isAuthenticated" :to="editPath(branch)" class="wiki-btn wiki-btn-sm">
          <Icon name="plus" :size="14" />{{ $t('nav.new_page') }}
        </RouterLink>
        <RouterLink v-if="isAuthenticated" :to="filesPath(branch)" class="wiki-btn wiki-btn-sm">
          <Icon name="folder" :size="14" />{{ $t('nav.files') }}
        </RouterLink>
        <RouterLink v-if="isAdmin" :to="{ name: 'admin-branches' }" class="wiki-btn wiki-btn-sm">
          <Icon name="branch" :size="14" />{{ $t('nav.branches') }}
        </RouterLink>
        <RouterLink v-if="isAdmin" :to="{ name: 'admin-users' }" class="wiki-btn wiki-btn-sm">
          <Icon name="user" :size="14" />{{ $t('nav.users') }}
        </RouterLink>
      </nav>

      <details v-if="isAuthenticated && user" ref="menu" class="account-menu relative">
        <summary class="account-menu-name">
          <span class="truncate">{{ user.name || user.email }}</span>
        </summary>
        <div class="account-menu-panel">
          <p class="truncate px-2.5 py-1 text-xs text-wiki-faint">{{ user.email }}</p>
          <RouterLink :to="{ name: 'account-password' }" class="account-menu-item">
            {{ $t('auth.change_password') }}
          </RouterLink>
          <button type="button" class="account-menu-item" @click="signOut">{{ $t('auth.sign_out') }}</button>
        </div>
      </details>
      <RouterLink v-else :to="{ name: 'login', query: { redirect: route.fullPath } }" class="wiki-btn wiki-btn-sm">
        {{ $t('auth.login') }}
      </RouterLink>
    </div>
  </header>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { branchesApi } from '@/api/branches'
import { localizeError } from '@/i18n'
import { useBranches } from '@/composables/useBranches'
import { invalidatePages } from '@/composables/usePages'
import PageHeader from '@/components/ui/PageHeader.vue'
import ModalForm from '@/components/ui/ModalForm.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import Icon from '@/components/ui/Icon.vue'

const { t } = useI18n()
const store = useBranches()

const error = ref('')
const notice = ref('')
const creating = ref(false)
const busy = ref(false)
const name = ref('')
const isPublic = ref(false)
const deleting = ref<string | null>(null)

async function reload() {
  await store.refresh()
}

function openCreate() {
  name.value = ''
  isPublic.value = false
  error.value = ''
  creating.value = true
}

async function create() {
  busy.value = true
  error.value = ''
  try {
    await branchesApi.create(name.value.trim().toLowerCase(), isPublic.value)
    creating.value = false
    notice.value = t('notice.branch_created')
    await reload()
  } catch (err) {
    error.value = localizeError(err, 'errors.save_failed')
  } finally {
    busy.value = false
  }
}

async function toggle(branchName: string, pub: boolean) {
  error.value = ''
  notice.value = ''
  try {
    await branchesApi.setPublic(branchName, pub)
    invalidatePages(branchName)
    notice.value = pub ? t('notice.branch_public') : t('notice.branch_private')
    await reload()
  } catch (err) {
    error.value = localizeError(err, 'errors.save_failed')
  }
}

async function remove() {
  if (!deleting.value) {
    return
  }

  busy.value = true
  error.value = ''
  try {
    await branchesApi.remove(deleting.value)
    invalidatePages(deleting.value)
    deleting.value = null
    notice.value = t('notice.branch_deleted')
    await reload()
  } catch (err) {
    deleting.value = null
    error.value = localizeError(err, 'errors.save_failed')
  } finally {
    busy.value = false
  }
}

onMounted(reload)
</script>

<template>
  <section>
    <PageHeader :title="$t('branches.title')" :hint="$t('branches.intro')">
      <template #actions>
        <button type="button" class="wiki-btn wiki-btn-solid" @click="openCreate">
          <Icon name="plus" :size="14" />{{ $t('branches.new') }}
        </button>
      </template>
    </PageHeader>

    <p v-if="notice" class="wiki-notice" role="status">{{ notice }}</p>
    <p v-if="error && !creating" class="wiki-alert" role="alert">{{ error }}</p>

    <div class="surface overflow-x-auto">
      <table class="wiki-table">
        <thead>
          <tr>
            <th>{{ $t('common.name') }}</th>
            <th>{{ $t('branches.access') }}</th>
            <th class="w-64">{{ $t('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="b in store.branches.value" :key="b.name">
            <td><RouterLink :to="b.path">{{ b.name }}</RouterLink></td>
            <td>
              <span class="wiki-badge">{{ b.public ? $t('branches.public') : $t('branches.private') }}</span>
            </td>
            <td>
              <div class="flex gap-1.5">
                <button type="button" class="wiki-btn wiki-btn-sm" @click="toggle(b.name, !b.public)">
                  {{ b.public ? $t('branches.make_private') : $t('branches.make_public') }}
                </button>
                <button
                  v-if="b.name !== 'main'"
                  type="button"
                  class="wiki-btn wiki-btn-sm wiki-btn-danger"
                  @click="deleting = b.name"
                >
                  {{ $t('common.delete') }}
                </button>
              </div>
            </td>
          </tr>
          <tr v-if="!store.branches.value.length">
            <EmptyState as="td" :colspan="3" :message="$t('media.empty')" />
          </tr>
        </tbody>
      </table>
    </div>

    <ModalForm
      v-if="creating"
      :title="$t('branches.new')"
      :submit-label="$t('common.create')"
      :busy="busy"
      @close="creating = false"
      @submit="create"
    >
      <p v-if="error" class="wiki-alert" role="alert">{{ error }}</p>
      <label class="wiki-label">
        {{ $t('common.name') }}
        <input v-model="name" class="wiki-input" :placeholder="$t('branches.name_placeholder')" spellcheck="false" required />
      </label>
      <label class="flex items-center gap-2 text-sm"><input v-model="isPublic" type="checkbox" />{{ $t('branches.public_label') }}</label>
    </ModalForm>

    <ModalForm
      v-if="deleting"
      :title="$t('common.delete')"
      :submit-label="$t('common.delete')"
      :busy="busy"
      @close="deleting = null"
      @submit="remove"
    >
      <p class="text-sm">{{ $t('branches.delete_confirm', { name: deleting }) }}</p>
    </ModalForm>
  </section>
</template>

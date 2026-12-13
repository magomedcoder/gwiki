<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { usersApi } from '@/api/users'
import type { ManagedUser } from '@/api/types'
import { localizeError, pageError, type PageError } from '@/i18n'
import PageHeader from '@/components/ui/PageHeader.vue'
import PageState from '@/components/ui/PageState.vue'
import ModalForm from '@/components/ui/ModalForm.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import Icon from '@/components/ui/Icon.vue'

const { t } = useI18n()

const users = ref<ManagedUser[]>([])
const loading = ref(true)
const pageErr = ref<PageError | null>(null)
const error = ref('')
const notice = ref('')
const busy = ref(false)

type Mode = null | 'create' | 'edit' | 'delete'
const mode = ref<Mode>(null)
const editing = ref<ManagedUser | null>(null)
const form = reactive({ first_name: '', last_name: '', email: '', password: '', admin: false, blocked: false })

async function load() {
  try {
    users.value = await usersApi.list()
  } catch (err) {
    pageErr.value = pageError(err, 'errors.load_failed')
  } finally {
    loading.value = false
  }
}

function open(m: Exclude<Mode, null>, user: ManagedUser | null = null) {
  error.value = ''
  editing.value = user
  Object.assign(form, {
    first_name: user?.first_name ?? '',
    last_name: user?.last_name ?? '',
    email: user?.email ?? '',
    password: '',
    admin: user?.admin ?? false,
    blocked: user?.blocked ?? false,
  })
  mode.value = m
}

function close() {
  mode.value = null
}

async function run(fn: () => Promise<void>, message: string) {
  busy.value = true
  error.value = ''
  try {
    await fn()
    notice.value = message
    close()
    await load()
  } catch (err) {
    error.value = localizeError(err, 'errors.save_failed')
  } finally {
    busy.value = false
  }
}

function submit() {
  if (mode.value === 'create') {
    return run(() => usersApi.create({ ...form }).then(() => undefined), t('notice.user_created'))
  }

  if (mode.value === 'edit' && editing.value) {
    const target = editing.value.email
    const body: Record<string, unknown> = {
      first_name: form.first_name,
      last_name: form.last_name,
      email: form.email,
      admin: form.admin,
      blocked: form.blocked,
    }
    if (form.password) {
      body.password = form.password
    }

    return run(() => usersApi.update(target, body), t('notice.user_updated'))
  }

  if (mode.value === 'delete' && editing.value) {
    const target = editing.value.email
    return run(() => usersApi.remove(target), t('notice.user_deleted'))
  }
}

async function toggleBlocked(u: ManagedUser) {
  error.value = ''
  try {
    await usersApi.update(u.email, { blocked: !u.blocked })
    notice.value = u.blocked ? t('notice.user_unblocked') : t('notice.user_blocked')
    await load()
  } catch (err) {
    error.value = localizeError(err, 'errors.save_failed')
  }
}

function displayName(u: ManagedUser) {
  return `${u.first_name} ${u.last_name}`.trim() || u.email
}

onMounted(load)
</script>

<template>
  <section>
    <PageHeader :title="$t('users.title')">
      <template #actions>
        <button type="button" class="wiki-btn wiki-btn-solid" @click="open('create')">
          <Icon name="plus" :size="14" />{{ $t('users.new') }}
        </button>
      </template>
    </PageHeader>

    <p v-if="notice" class="wiki-notice" role="status">{{ notice }}</p>
    <p v-if="error && !mode" class="wiki-alert" role="alert">{{ error }}</p>

    <PageState :loading="loading" :error="pageErr">
      <div class="surface overflow-x-auto">
        <table class="wiki-table">
          <thead>
            <tr>
              <th>{{ $t('common.name') }}</th>
              <th>{{ $t('users.email') }}</th>
              <th>{{ $t('users.status') }}</th>
              <th class="w-56">{{ $t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in users" :key="u.email">
              <td>
                {{ displayName(u) }}
                <span v-if="u.self" class="ms-1 text-xs text-wiki-faint">({{ $t('users.self') }})</span>
              </td>
              <td class="text-wiki-muted">{{ u.email }}</td>
              <td class="space-x-1">
                <span v-if="u.admin" class="wiki-badge">{{ $t('users.administrator') }}</span>
                <span v-if="u.blocked" class="wiki-badge">{{ $t('users.blocked') }}</span>
              </td>
              <td>
                <div class="flex flex-wrap gap-1.5">
                  <button type="button" class="wiki-btn wiki-btn-sm" @click="open('edit', u)">{{ $t('common.edit') }}</button>
                  <template v-if="!u.self">
                    <button type="button" class="wiki-btn wiki-btn-sm" @click="toggleBlocked(u)">
                      {{ u.blocked ? $t('users.unblock') : $t('users.block') }}
                    </button>
                    <button type="button" class="wiki-btn wiki-btn-sm wiki-btn-danger" @click="open('delete', u)">
                      {{ $t('common.delete') }}
                    </button>
                  </template>
                </div>
              </td>
            </tr>
            <tr v-if="!users.length">
              <EmptyState as="td" :colspan="4" :message="$t('media.empty')" />
            </tr>
          </tbody>
        </table>
      </div>
    </PageState>

    <ModalForm
      v-if="mode === 'create' || mode === 'edit'"
      :title="mode === 'create' ? $t('users.new') : $t('users.edit_title')"
      :submit-label="$t('common.save')"
      :busy="busy"
      @close="close"
      @submit="submit"
    >
      <p v-if="error" class="wiki-alert" role="alert">{{ error }}</p>
      <div class="grid grid-cols-2 gap-3">
        <label class="wiki-label">{{ $t('users.first_name') }}<input v-model="form.first_name" class="wiki-input" required /></label>
        <label class="wiki-label">{{ $t('users.last_name') }}<input v-model="form.last_name" class="wiki-input" required /></label>
      </div>
      <label class="wiki-label">
        {{ $t('users.email') }}
        <input v-model="form.email" type="email" class="wiki-input" spellcheck="false" required />
      </label>
      <label class="wiki-label">
        {{ mode === 'create' ? $t('users.password') : $t('users.new_password') }}
        <input
          v-model="form.password"
          type="password"
          class="wiki-input"
          autocomplete="new-password"
          :required="mode === 'create'"
          :placeholder="mode === 'edit' ? $t('users.password_placeholder') : ''"
        />
      </label>
      <label class="flex items-center gap-2 text-sm"><input v-model="form.admin" type="checkbox" />{{ $t('users.admin') }}</label>
      <label v-if="mode === 'edit' && editing && !editing.self" class="flex items-center gap-2 text-sm">
        <input v-model="form.blocked" type="checkbox" />{{ $t('users.blocked_label') }}
      </label>
    </ModalForm>

    <ModalForm
      v-if="mode === 'delete' && editing"
      :title="$t('users.delete_title')"
      :submit-label="$t('common.delete')"
      :busy="busy"
      @close="close"
      @submit="submit"
    >
      <p v-if="error" class="wiki-alert" role="alert">{{ error }}</p>
      <p class="text-sm">{{ $t('users.delete_confirm', { name: displayName(editing) }) }}</p>
    </ModalForm>
  </section>
</template>

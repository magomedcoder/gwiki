<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import ModalForm from '@/components/ui/ModalForm.vue'
import MarkdownView from '@/components/wiki/MarkdownView.vue'

defineEmits<{
  close: []
}>()

const { t, locale } = useI18n()

type Item = { 
  id: string
  title: string
  lead: string
  source: string
  note?: string
}

const items = computed<Item[]>(() => {
  void locale.value
  const live = (id: string, prefix: string, source: string): Item => ({
    id,
    title: t(`${prefix}.title`),
    lead: t(`${prefix}.lead`),
    source,
  })
  const note = (id: string, prefix: string, source: string): Item => ({
    ...live(id, prefix, source),
    note: t(`${prefix}.note`),
  })

  return [
    live('headings', 'help.headings', `# ${t('help.headings.h1')}\n## ${t('help.headings.h2')}\n### ${t('help.headings.h3')}\n#### ${t('help.headings.h4')}\n##### ${t('help.headings.h5')}\n###### ${t('help.headings.h6')}`),
    live('paragraphs', 'help.paragraphs', `${t('help.paragraphs.a')}\n\n${t('help.paragraphs.b')}`),
    live('emphasis', 'help.emphasis', t('help.emphasis.sample')),
    live('strike', 'help.strike', t('help.strike.sample')),
    live('inline-code', 'help.inline_code', t('help.inline_code.sample')),
    live('code-block', 'help.code_block', '```\ngwiki -data ./data\n```'),
    live('lists', 'help.lists', `- ${t('help.lists.a')}\n- ${t('help.lists.b')}\n* ${t('help.lists.c')}`),
    live('ordered', 'help.ordered', `1. ${t('help.ordered.a')}\n2. ${t('help.ordered.b')}\n3. ${t('help.ordered.c')}`),
    live('quote', 'help.quote', `> ${t('help.quote.a')}\n> ${t('help.quote.b')}`),
    live('rule', 'help.rule', `${t('help.rule.before')}\n\n---\n\n${t('help.rule.after')}`),
    live('links', 'help.links', t('help.links.sample')),
    note('images', 'help.images', '![alt](photo.png)\n![alt](photo.png =400x300)\n![alt](photo.png =400x)\n![alt](photo.png =x240)'),
    note('video', 'help.video', '![clip](clip.mp4)\n![clip](clip.mp4 =640x360)'),
    live('table', 'help.table', `| ${t('help.table.col_a')} | ${t('help.table.col_b')} |\n| --- | --- |\n| ${t('help.table.cell_a')} | ${t('help.table.cell_b')} |`),
    live('combine', 'help.combine', t('help.combine.sample')),
  ]
})
</script>

<template>
  <ModalForm :title="$t('help.title')" hide-submit xl @close="$emit('close')">
    <p class="m-0 text-sm text-wiki-muted">{{ $t('help.intro') }}</p>
    <p class="m-0 text-sm text-wiki-muted">{{ $t('help.limits') }}</p>

    <section v-for="item in items" :id="item.id" :key="item.id" class="border-t border-wiki-line-soft pt-3">
      <h3 class="font-serif text-base text-wiki-ink">{{ item.title }}</h3>
      <p class="mb-2 text-sm text-wiki-muted">{{ item.lead }}</p>
      <div class="grid gap-3 md:grid-cols-2">
        <div>
          <p class="mb-1 text-xs font-semibold uppercase tracking-wide text-wiki-faint">{{ $t('help.write') }}</p>
          <pre class="surface m-0 overflow-x-auto bg-wiki-well p-3 font-mono text-sm whitespace-pre-wrap">{{ item.source }}</pre>
        </div>
        <div>
          <p class="mb-1 text-xs font-semibold uppercase tracking-wide text-wiki-faint">{{ $t('help.see') }}</p>
          <div class="surface p-3">
            <p v-if="item.note" class="m-0 text-sm text-wiki-muted">{{ item.note }}</p>
            <MarkdownView v-else :source="item.source" />
          </div>
        </div>
      </div>
    </section>
  </ModalForm>
</template>

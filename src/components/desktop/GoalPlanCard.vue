<template>
    <section class="goal-plan" aria-labelledby="goal-plan-title">
        <div class="goal-plan-header">
            <div class="d-flex align-center ga-2">
                <v-icon :icon="mdiNotebookEditOutline" size="20" class="text-medium-emphasis"/>
                <h2 id="goal-plan-title" class="text-title-medium font-weight-bold">My plan</h2>
                <span class="text-body-small text-medium-emphasis" v-if="!editing && updatedText">{{ updatedText }}</span>
            </div>
            <div class="d-flex align-center ga-2" v-if="editing">
                <v-btn-toggle density="compact" variant="outlined" divided mandatory v-model="editorTab">
                    <v-btn value="write" size="small">Write</v-btn>
                    <v-btn value="preview" size="small">Preview</v-btn>
                </v-btn-toggle>
                <v-btn variant="text" color="default" :disabled="saving" @click="cancelEdit">{{ tt('Cancel') }}</v-btn>
                <v-btn color="primary" :loading="saving" :disabled="tooLong" @click="save">{{ tt('Save') }}</v-btn>
            </div>
            <v-btn variant="tonal" color="primary" size="small" :prepend-icon="mdiPencilOutline"
                   :disabled="loading" @click="startEdit" v-else>
                {{ hasPlan ? tt('Edit') : 'Write plan' }}
            </v-btn>
        </div>

        <template v-if="editing">
            <v-textarea class="goal-plan-editor" variant="outlined" auto-grow rows="6" max-rows="24"
                        autofocus hide-details="auto"
                        placeholder="Write your plan in plain words. Markdown works: # heading, - list, - [ ] to-do, **bold**, [link](https://…)"
                        :error-messages="tooLong ? `Keep it under ${GOAL_PLAN_MAX_LENGTH} characters` : undefined"
                        v-model="draft"
                        v-show="editorTab === 'write'"
                        @keydown.meta.enter.prevent="save"
                        @keydown.ctrl.enter.prevent="save"/>
            <div class="goal-plan-markdown goal-plan-preview" v-show="editorTab === 'preview'">
                <!-- eslint-disable-next-line vue/no-v-html -- renderMarkdown escapes all user text before adding its own tags -->
                <div v-html="draftHtml" v-if="draftHtml"></div>
                <p class="text-medium-emphasis" v-else>Nothing to preview yet.</p>
            </div>
            <div class="d-flex justify-space-between text-body-small text-medium-emphasis">
                <span>Markdown supported · Ctrl/⌘ + Enter to save</span>
                <span :class="{ 'text-error': tooLong }">{{ draft.length }} / {{ GOAL_PLAN_MAX_LENGTH }}</span>
            </div>
        </template>

        <template v-else>
            <v-skeleton-loader type="paragraph" v-if="loading"/>
            <!-- eslint-disable-next-line vue/no-v-html -- renderMarkdown escapes all user text before adding its own tags -->
            <div class="goal-plan-markdown" v-html="planHtml" v-else-if="hasPlan"></div>
            <button type="button" class="goal-plan-empty" @click="startEdit" v-else>
                Why these goals, and how will you get there? Write your plan in plain words — it stays at the top of this page.
            </button>
        </template>
    </section>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useGoalsStore } from '@/stores/goal.ts';

import { GOAL_PLAN_MAX_LENGTH } from '@/models/goal.ts';

import { renderMarkdown } from '@/lib/markdown.ts';

import {
    mdiNotebookEditOutline,
    mdiPencilOutline
} from '@mdi/js';

const emit = defineEmits<{
    (e: 'saved'): void;
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    (e: 'error', error: any): void;
}>();

const { tt } = useI18n();
const goalsStore = useGoalsStore();

const loading = ref<boolean>(!goalsStore.goalPlanLoaded);
const editing = ref<boolean>(false);
const saving = ref<boolean>(false);
const editorTab = ref<'write' | 'preview'>('write');
const draft = ref<string>('');
const savedAt = ref<Date | null>(null);

const hasPlan = computed<boolean>(() => !!goalsStore.goalPlan.trim());
const planHtml = computed<string>(() => renderMarkdown(goalsStore.goalPlan));
const draftHtml = computed<string>(() => renderMarkdown(draft.value));
const tooLong = computed<boolean>(() => [...draft.value].length > GOAL_PLAN_MAX_LENGTH);
const updatedText = computed<string>(() => savedAt.value ? 'Saved just now' : '');

function startEdit(): void {
    draft.value = goalsStore.goalPlan;
    editorTab.value = 'write';
    editing.value = true;
}

function cancelEdit(): void {
    editing.value = false;
    draft.value = '';
}

function save(): void {
    if (saving.value || tooLong.value) {
        return;
    }

    saving.value = true;

    goalsStore.saveGoalPlan({ content: draft.value }).then(() => {
        saving.value = false;
        editing.value = false;
        savedAt.value = new Date();
        emit('saved');
    }).catch(error => {
        saving.value = false;
        emit('error', error);
    });
}

function reload(force: boolean): void {
    loading.value = !goalsStore.goalPlanLoaded;

    goalsStore.loadGoalPlan({ force: force }).then(() => {
        loading.value = false;
    }).catch(error => {
        loading.value = false;
        emit('error', error);
    });
}

defineExpose({
    reload
});

reload(false);
</script>

<style>
.goal-plan {
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 18px 22px;
    border-radius: var(--ebk-radius-xl, 16px);
    background-color: rgb(var(--v-theme-surface));
    border: 1px solid rgba(var(--ebk-border), 0.1);
    box-shadow: var(--ebk-shadow-sm);
}

.goal-plan-header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
}

.goal-plan-empty {
    text-align: start;
    padding: 14px 16px;
    border: 1px dashed rgba(var(--ebk-border), 0.25);
    border-radius: var(--ebk-radius-md, 10px);
    color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity));
    background: transparent;
    font: inherit;
    cursor: pointer;
}

.goal-plan-empty:hover {
    border-color: rgb(var(--v-theme-primary));
}

.goal-plan-preview {
    min-height: 120px;
    padding: 12px 16px;
    border: 1px solid rgba(var(--ebk-border), 0.15);
    border-radius: var(--ebk-radius-md, 10px);
}

.goal-plan-markdown {
    line-height: 1.6;
    overflow-wrap: anywhere;
}

.goal-plan-markdown > :first-child {
    margin-top: 0;
}

.goal-plan-markdown > :last-child {
    margin-bottom: 0;
}

.goal-plan-markdown h2,
.goal-plan-markdown h3,
.goal-plan-markdown h4,
.goal-plan-markdown h5,
.goal-plan-markdown h6 {
    margin: 16px 0 6px;
    line-height: 1.3;
}

.goal-plan-markdown h2 {
    font-size: 1.25rem;
}

.goal-plan-markdown h3 {
    font-size: 1.1rem;
}

.goal-plan-markdown h4,
.goal-plan-markdown h5,
.goal-plan-markdown h6 {
    font-size: 1rem;
}

.goal-plan-markdown p,
.goal-plan-markdown ul,
.goal-plan-markdown ol,
.goal-plan-markdown blockquote,
.goal-plan-markdown pre {
    margin: 0 0 10px;
}

.goal-plan-markdown ul,
.goal-plan-markdown ol {
    padding-inline-start: 22px;
}

.goal-plan-markdown li.md-task {
    list-style: none;
    margin-inline-start: -20px;
}

.goal-plan-markdown li.md-task input {
    margin-inline-end: 6px;
    accent-color: rgb(var(--v-theme-primary));
}

.goal-plan-markdown blockquote {
    padding: 4px 12px;
    border-inline-start: 3px solid rgba(var(--v-theme-primary), 0.5);
    color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity));
}

.goal-plan-markdown code {
    padding: 1px 5px;
    border-radius: 4px;
    font-size: 0.9em;
    background-color: rgba(var(--ebk-code-background), 1);
}

.goal-plan-markdown pre {
    padding: 10px 12px;
    border-radius: 8px;
    overflow-x: auto;
    background-color: rgba(var(--ebk-code-background), 1);
}

.goal-plan-markdown pre code {
    padding: 0;
    background: none;
}

.goal-plan-markdown hr {
    border: 0;
    border-top: 1px solid rgba(var(--ebk-border), 0.15);
    margin: 14px 0;
}

.goal-plan-markdown a {
    color: rgb(var(--v-theme-primary));
}
</style>

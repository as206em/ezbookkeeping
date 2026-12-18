<template>
    <f7-page @page:afterin="onPageAfterIn">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"/>
            <f7-nav-title title="My plan"/>
            <f7-nav-right :class="{ disabled: loading || saving || tooLong }">
                <f7-link :text="tt('Save')" @click="save"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <f7-block class="margin-vertical-half">
            <f7-segmented strong>
                <f7-button text="Write" :active="tab === 'write'" @click="tab = 'write'"></f7-button>
                <f7-button text="Preview" :active="tab === 'preview'" @click="tab = 'preview'"></f7-button>
            </f7-segmented>
        </f7-block>

        <f7-list strong inset dividers class="margin-vertical" v-show="tab === 'write'">
            <f7-list-input type="textarea" class="goal-mobile-plan-input"
                           placeholder="Write your plan in plain words. Markdown works: # heading, - list, - [ ] to-do, **bold**"
                           :disabled="loading"
                           :value="draft"
                           @input="draft = $event.target.value"></f7-list-input>
        </f7-list>

        <f7-block strong inset class="margin-vertical goal-mobile-plan-markdown" v-show="tab === 'preview'">
            <!-- eslint-disable-next-line vue/no-v-html -- renderMarkdown escapes all user text before adding its own tags -->
            <div v-html="draftHtml" v-if="draftHtml"></div>
            <p class="goal-mobile-plan-muted" v-else>Nothing to preview yet.</p>
        </f7-block>

        <f7-block-footer class="goal-mobile-plan-footer">
            <span>Markdown supported</span>
            <span :class="{ 'goal-mobile-plan-error': tooLong }">{{ draftLength }} / {{ GOAL_PLAN_MAX_LENGTH }}</span>
        </f7-block-footer>
    </f7-page>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import type { Router } from 'framework7/types';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents, showLoading, hideLoading } from '@/lib/ui/mobile.ts';

import { useGoalsStore } from '@/stores/goal.ts';

import { GOAL_PLAN_MAX_LENGTH } from '@/models/goal.ts';

import { renderMarkdown } from '@/lib/markdown.ts';

const props = defineProps<{
    f7route: Router.Route;
    f7router: Router.Router;
}>();

const { tt } = useI18n();
const { routeBackOnError, showToast } = useI18nUIComponents();

const goalsStore = useGoalsStore();

const loading = ref<boolean>(true);
const saving = ref<boolean>(false);
const loadingError = ref<unknown | null>(null);
const tab = ref<'write' | 'preview'>('write');
const draft = ref<string>('');

const draftHtml = computed<string>(() => renderMarkdown(draft.value));
const draftLength = computed<number>(() => [...draft.value].length);
const tooLong = computed<boolean>(() => draftLength.value > GOAL_PLAN_MAX_LENGTH);

// eslint-disable-next-line @typescript-eslint/no-explicit-any
function handleError(error: any): void {
    if (!error?.processed) {
        showToast(error?.message || error);
    }
}

function save(): void {
    if (loading.value || saving.value) {
        return;
    }

    if (tooLong.value) {
        showToast(`Keep it under ${GOAL_PLAN_MAX_LENGTH} characters`);
        return;
    }

    saving.value = true;
    showLoading(() => saving.value);

    goalsStore.saveGoalPlan({ content: draft.value }).then(() => {
        saving.value = false;
        hideLoading();
        showToast('Plan saved');
        props.f7router.back();
    }).catch(error => {
        saving.value = false;
        hideLoading();
        handleError(error);
    });
}

function onPageAfterIn(): void {
    routeBackOnError(props.f7router, loadingError);
}

goalsStore.loadGoalPlan({ force: true }).then(content => {
    draft.value = content;
    loading.value = false;
}).catch(error => {
    loading.value = false;
    loadingError.value = error;
    handleError(error);
});
</script>

<style>
.goal-mobile-plan-input textarea {
    min-height: 260px;
    line-height: 1.5;
}

.block-footer.goal-mobile-plan-footer {
    margin-top: 12px;
    display: flex;
    justify-content: space-between;
}

.goal-mobile-plan-error {
    color: var(--f7-color-red);
}

.goal-mobile-plan-muted {
    color: var(--f7-text-color-secondary, rgba(0, 0, 0, 0.55));
}

.goal-mobile-plan-markdown {
    line-height: 1.55;
    overflow-wrap: anywhere;
}

.goal-mobile-plan-markdown h2,
.goal-mobile-plan-markdown h3,
.goal-mobile-plan-markdown h4,
.goal-mobile-plan-markdown h5,
.goal-mobile-plan-markdown h6 {
    margin: 12px 0 4px;
    font-size: 1.05em;
    line-height: 1.3;
}

.goal-mobile-plan-markdown h2 {
    font-size: 1.2em;
}

.goal-mobile-plan-markdown p,
.goal-mobile-plan-markdown ul,
.goal-mobile-plan-markdown ol,
.goal-mobile-plan-markdown blockquote,
.goal-mobile-plan-markdown pre {
    margin: 0 0 8px;
}

.goal-mobile-plan-markdown > div > :first-child {
    margin-top: 0;
}

.goal-mobile-plan-markdown > div > :last-child {
    margin-bottom: 0;
}

.goal-mobile-plan-markdown ul,
.goal-mobile-plan-markdown ol {
    padding-inline-start: 20px;
}

.goal-mobile-plan-markdown li.md-task {
    list-style: none;
    margin-inline-start: -18px;
}

.goal-mobile-plan-markdown blockquote {
    padding: 2px 10px;
    border-inline-start: 3px solid var(--f7-theme-color);
    opacity: 0.8;
}

.goal-mobile-plan-markdown code {
    padding: 1px 4px;
    border-radius: 4px;
    font-size: 0.9em;
    background-color: rgba(127, 127, 127, 0.15);
}

.goal-mobile-plan-markdown pre {
    padding: 8px 10px;
    border-radius: 8px;
    overflow-x: auto;
    background-color: rgba(127, 127, 127, 0.15);
}

.goal-mobile-plan-markdown pre code {
    padding: 0;
    background: none;
}

.goal-mobile-plan-markdown hr {
    border: 0;
    border-top: 1px solid rgba(127, 127, 127, 0.3);
}
</style>

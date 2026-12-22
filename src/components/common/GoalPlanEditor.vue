<template>
    <markdown-editor ref="markdownEditor"
                     placeholder="Why these goals, and how will you get there? Write your plan here…"
                     :loading="loading"
                     :show-toolbar="status === 'error' || tooLong"
                     :status-text="statusText"
                     :status-error="status === 'error' || tooLong"
                     @update:model-value="onChange"
                     @blur="flushSave"/>
</template>

<script setup lang="ts">
import MarkdownEditor from '@/components/common/MarkdownEditor.vue';

import { ref, computed, useTemplateRef, onMounted, onBeforeUnmount } from 'vue';

import { useGoalsStore } from '@/stores/goal.ts';

import { GOAL_PLAN_MAX_LENGTH } from '@/models/goal.ts';

type SaveStatus = 'idle' | 'pending' | 'saving' | 'saved' | 'error';

const SAVE_DELAY_MS = 800;

const emit = defineEmits<{
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    (e: 'error', error: any): void;
}>();

const goalsStore = useGoalsStore();

const markdownEditor = useTemplateRef<InstanceType<typeof MarkdownEditor>>('markdownEditor');

const loading = ref<boolean>(true);
const status = ref<SaveStatus>('idle');
const length = ref<number>(0);
let saveTimer: ReturnType<typeof setTimeout> | null = null;
let saving = false;
let saveAgain = false;
let lastSaved = '';

const tooLong = computed<boolean>(() => length.value > GOAL_PLAN_MAX_LENGTH);
const statusText = computed<string>(() => {
    if (tooLong.value) {
        return `Too long: ${length.value} / ${GOAL_PLAN_MAX_LENGTH}`;
    } else if (status.value === 'pending' || status.value === 'saving') {
        return 'Saving…';
    } else if (status.value === 'saved') {
        return 'Saved';
    } else if (status.value === 'error') {
        return 'Not saved';
    }

    return '';
});

// runs before the editor component is torn down, so the last text can still be read
onBeforeUnmount(() => {
    flushSave();
});

function currentMarkdown(): string {
    return markdownEditor.value?.getMarkdown() ?? '';
}

function onChange(content: string): void {
    length.value = [...content].length;
    scheduleSave();
}

function scheduleSave(): void {
    if (saveTimer) {
        clearTimeout(saveTimer);
    }

    status.value = 'pending';
    saveTimer = setTimeout(() => {
        saveTimer = null;
        save();
    }, SAVE_DELAY_MS);
}

function flushSave(): void {
    if (saveTimer) {
        clearTimeout(saveTimer);
        saveTimer = null;
        save();
    }
}

function save(): void {
    if (loading.value || !markdownEditor.value) {
        return;
    }

    if (saving) {
        saveAgain = true;
        return;
    }

    const content = currentMarkdown();

    if ([...content].length > GOAL_PLAN_MAX_LENGTH) {
        status.value = 'error';
        return;
    }

    if (content === lastSaved) {
        status.value = status.value === 'pending' ? 'saved' : status.value;
        return;
    }

    saving = true;
    status.value = 'saving';

    goalsStore.saveGoalPlan({ content: content }).then(() => {
        lastSaved = content;
        status.value = 'saved';
    }).catch(error => {
        status.value = 'error';
        emit('error', error);
    }).finally(() => {
        saving = false;

        if (saveAgain) {
            saveAgain = false;
            save();
        }
    });
}

function setContent(content: string): void {
    lastSaved = content;
    length.value = [...content].length;
    markdownEditor.value?.setMarkdown(content);
}

// whether the editor holds text the server may not have yet, which a reload must never replace
function hasLocalEdits(): boolean {
    return status.value === 'pending' || status.value === 'saving' || status.value === 'error' || !!markdownEditor.value?.hasFocus();
}

function reload(force: boolean): void {
    if (force && hasLocalEdits()) {
        return;
    }

    loading.value = !goalsStore.goalPlanLoaded;
    const contentBeforeLoad = loading.value ? null : currentMarkdown();

    goalsStore.loadGoalPlan({ force: force }).then(content => {
        if (contentBeforeLoad !== null && (hasLocalEdits() || currentMarkdown() !== contentBeforeLoad)) {
            // the user started editing while the plan was loading
            return;
        }

        setContent(content);
        loading.value = false;
    }).catch(error => {
        // loading stays true after a failed first load, so the empty editor cannot be saved over the stored plan
        emit('error', error);
    });
}

defineExpose({
    reload
});

onMounted(() => {
    reload(false);
});
</script>

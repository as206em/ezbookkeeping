<template>
    <div class="markdown-editor" :class="{ 'markdown-editor-loading': loading, 'markdown-editor-editing': toolbarVisible }"
         @focusin="focused = true" @focusout="onFocusOut">
        <div class="markdown-editor-toolbar" role="toolbar" aria-label="Formatting" v-if="editor" v-show="toolbarVisible">
            <button type="button" class="markdown-editor-tool"
                    :class="{ 'markdown-editor-tool-active': tool.active?.() }"
                    :title="tool.title" :aria-label="tool.title" :aria-pressed="tool.active ? !!tool.active() : undefined"
                    :disabled="loading || disabled || (tool.enabled && !tool.enabled())"
                    :key="tool.title" v-for="tool in tools"
                    @mousedown.prevent
                    @click="tool.run()">
                <svg viewBox="0 0 24 24" aria-hidden="true"><path :d="tool.icon"/></svg>
            </button>
            <span class="markdown-editor-status" :class="{ 'markdown-editor-status-error': statusError }" aria-live="polite">{{ statusText }}</span>
        </div>
        <editor-content class="markdown-editor-content" :editor="editor"/>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { useEditor, EditorContent } from '@tiptap/vue-3';
import StarterKit from '@tiptap/starter-kit';
import { Markdown } from '@tiptap/markdown';
import { TaskList, TaskItem } from '@tiptap/extension-list';
import { Placeholder } from '@tiptap/extensions';

import {
    mdiFormatBold,
    mdiFormatItalic,
    mdiFormatStrikethrough,
    mdiFormatHeaderPound,
    mdiFormatListBulleted,
    mdiFormatListNumbered,
    mdiFormatListChecks,
    mdiFormatQuoteClose,
    mdiLinkVariant,
    mdiUndo,
    mdiRedo
} from '@mdi/js';

interface Tool {
    readonly title: string;
    readonly icon: string;
    readonly run: () => void;
    readonly active?: () => boolean;
    readonly enabled?: () => boolean;
}

const SAFE_LINK_PATTERN = /^(https?:\/\/|mailto:)/i;

const props = defineProps<{
    modelValue?: string; // markdown
    placeholder: string;
    loading?: boolean; // the content is not there yet, so it cannot be edited
    disabled?: boolean;
    showToolbar?: boolean; // the toolbar otherwise only shows while editing
    statusText?: string;
    statusError?: boolean;
}>();

const emit = defineEmits<{
    (e: 'update:modelValue', value: string): void;
    (e: 'blur'): void;
}>();

const focused = ref<boolean>(false);
let currentValue = props.modelValue ?? '';

const toolbarVisible = computed<boolean>(() => props.showToolbar || focused.value);
const editable = computed<boolean>(() => !props.loading && !props.disabled);

const editor = useEditor({
    content: currentValue,
    contentType: 'markdown',
    editable: editable.value,
    extensions: [
        StarterKit.configure({
            heading: { levels: [1, 2, 3] },
            codeBlock: false,
            link: {
                openOnClick: false,
                autolink: true,
                defaultProtocol: 'https',
                protocols: ['http', 'https', 'mailto'],
                isAllowedUri: url => SAFE_LINK_PATTERN.test(url)
            }
        }),
        TaskList,
        TaskItem.configure({ nested: true }),
        Placeholder.configure({ placeholder: props.placeholder }),
        Markdown
    ],
    onUpdate: ({ editor: instance, transaction }) => {
        if (!editable.value || !transaction.docChanged) {
            return;
        }

        currentValue = instance.isEmpty ? '' : instance.getMarkdown().trim();
        emit('update:modelValue', currentValue);
    },
    onBlur: () => {
        emit('blur');
    }
});

// keeps the toolbar while focus moves between the text and the toolbar buttons (e.g. with Tab)
function onFocusOut(event: FocusEvent): void {
    const wrapper = event.currentTarget as HTMLElement;
    const next = event.relatedTarget as Node | null;

    if (!next || !wrapper.contains(next)) {
        focused.value = false;
    }
}

function chain() {
    return editor.value!.chain().focus();
}

function isActive(name: string, attrs?: Record<string, unknown>): boolean {
    return !!editor.value?.isActive(name, attrs);
}

function toggleLink(): void {
    if (isActive('link')) {
        chain().extendMarkRange('link').unsetLink().run();
        return;
    }

    const input = window.prompt('Link address', 'https://');
    const url = input?.trim();

    if (!url || url === 'https://') {
        return;
    }

    const href = SAFE_LINK_PATTERN.test(url) ? url : `https://${url}`;
    chain().extendMarkRange('link').setLink({ href: href }).run();
}

const tools: Tool[] = [
    { title: 'Bold', icon: mdiFormatBold, run: () => chain().toggleBold().run(), active: () => isActive('bold') },
    { title: 'Italic', icon: mdiFormatItalic, run: () => chain().toggleItalic().run(), active: () => isActive('italic') },
    { title: 'Strikethrough', icon: mdiFormatStrikethrough, run: () => chain().toggleStrike().run(), active: () => isActive('strike') },
    { title: 'Heading', icon: mdiFormatHeaderPound, run: () => chain().toggleHeading({ level: 2 }).run(), active: () => isActive('heading') },
    { title: 'Bullet list', icon: mdiFormatListBulleted, run: () => chain().toggleBulletList().run(), active: () => isActive('bulletList') },
    { title: 'Numbered list', icon: mdiFormatListNumbered, run: () => chain().toggleOrderedList().run(), active: () => isActive('orderedList') },
    { title: 'Checklist', icon: mdiFormatListChecks, run: () => chain().toggleTaskList().run(), active: () => isActive('taskList') },
    { title: 'Quote', icon: mdiFormatQuoteClose, run: () => chain().toggleBlockquote().run(), active: () => isActive('blockquote') },
    { title: 'Link', icon: mdiLinkVariant, run: toggleLink, active: () => isActive('link') },
    { title: 'Undo', icon: mdiUndo, run: () => chain().undo().run(), enabled: () => !!editor.value?.can().undo() },
    { title: 'Redo', icon: mdiRedo, run: () => chain().redo().run(), enabled: () => !!editor.value?.can().redo() }
];

function getMarkdown(): string {
    const instance = editor.value;

    if (!instance || instance.isEmpty) {
        return '';
    }

    return instance.getMarkdown().trim();
}

function setMarkdown(content: string): void {
    currentValue = content;
    editor.value?.commands.setContent(content, { contentType: 'markdown', emitUpdate: false });
}

function hasFocus(): boolean {
    return focused.value || !!editor.value?.isFocused;
}

watch(editable, value => {
    editor.value?.setEditable(value, false);
});

watch(() => props.modelValue, value => {
    if (value !== undefined && value !== currentValue) {
        setMarkdown(value);
    }
});

defineExpose({
    getMarkdown,
    setMarkdown,
    hasFocus
});
</script>

<style>
.markdown-editor {
    display: flex;
    flex-direction: column;
    min-width: 0;
}

.markdown-editor-loading .markdown-editor-content {
    opacity: 0.5;
}

.markdown-editor-toolbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 2px;
    padding: 4px;
    border-bottom: 1px solid rgba(127, 127, 127, 0.18);
}

.markdown-editor-tool {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    padding: 0;
    border: 0;
    border-radius: 6px;
    background: transparent;
    color: inherit;
    opacity: 0.7;
    cursor: pointer;
}

.markdown-editor-tool svg {
    width: 20px;
    height: 20px;
    fill: currentColor;
}

.markdown-editor-tool:hover:not(:disabled) {
    opacity: 1;
    background-color: rgba(127, 127, 127, 0.14);
}

.markdown-editor-tool:focus-visible {
    outline: 2px solid currentColor;
    outline-offset: -2px;
}

.markdown-editor-tool-active {
    opacity: 1;
    background-color: rgba(127, 127, 127, 0.22);
}

.markdown-editor-tool:disabled {
    opacity: 0.3;
    cursor: default;
}

.markdown-editor-status {
    margin-inline-start: auto;
    padding: 0 8px;
    font-size: 12px;
    opacity: 0.6;
    white-space: nowrap;
}

.markdown-editor-status-error {
    opacity: 1;
    color: #d32f2f;
}

.markdown-editor-content {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
}

.markdown-editor-content .tiptap {
    min-height: 140px;
    padding: 10px 14px;
    outline: none;
    line-height: 1.6;
    overflow-wrap: anywhere;
}

.markdown-editor-content .tiptap > :first-child {
    margin-top: 0;
}

.markdown-editor-content .tiptap > :last-child {
    margin-bottom: 0;
}

.markdown-editor-content .tiptap p.is-editor-empty:first-child::before {
    content: attr(data-placeholder);
    float: left;
    height: 0;
    opacity: 0.5;
    pointer-events: none;
}

.markdown-editor-content .tiptap h1,
.markdown-editor-content .tiptap h2,
.markdown-editor-content .tiptap h3 {
    margin: 12px 0 4px;
    line-height: 1.3;
}

.markdown-editor-content .tiptap h1 {
    font-size: 1.35rem;
}

.markdown-editor-content .tiptap h2 {
    font-size: 1.2rem;
}

.markdown-editor-content .tiptap h3 {
    font-size: 1.05rem;
}

.markdown-editor-content .tiptap p,
.markdown-editor-content .tiptap ul,
.markdown-editor-content .tiptap ol,
.markdown-editor-content .tiptap blockquote {
    margin: 0 0 6px;
}

.markdown-editor-content .tiptap ul,
.markdown-editor-content .tiptap ol {
    padding-inline-start: 22px;
}

.markdown-editor-content .tiptap li > p {
    margin: 0;
}

.markdown-editor-content .tiptap ul[data-type="taskList"] {
    list-style: none;
    padding-inline-start: 2px;
}

.markdown-editor-content .tiptap ul[data-type="taskList"] li {
    display: flex;
    align-items: flex-start;
    gap: 8px;
}

.markdown-editor-content .tiptap ul[data-type="taskList"] li > label {
    flex: 0 0 auto;
    margin-top: 2px;
    user-select: none;
}

.markdown-editor-content .tiptap ul[data-type="taskList"] li > div {
    flex: 1 1 auto;
}

.markdown-editor-content .tiptap ul[data-type="taskList"] li[data-checked="true"] > div {
    opacity: 0.6;
    text-decoration: line-through;
}

.markdown-editor-content .tiptap blockquote {
    padding: 2px 12px;
    border-inline-start: 3px solid rgba(127, 127, 127, 0.4);
    opacity: 0.85;
}

.markdown-editor-content .tiptap code {
    padding: 1px 5px;
    border-radius: 4px;
    font-size: 0.9em;
    background-color: rgba(127, 127, 127, 0.15);
}

.markdown-editor-content .tiptap hr {
    border: 0;
    border-top: 1px solid rgba(127, 127, 127, 0.3);
    margin: 12px 0;
}

.markdown-editor-content .tiptap a {
    color: inherit;
    text-decoration: underline;
    cursor: text;
}
</style>

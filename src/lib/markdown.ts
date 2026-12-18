// A small markdown renderer for user-written notes (e.g. the goal plan).
// The whole text is HTML-escaped before any markdown is applied, so the output never contains markup the user typed:
// only the tags produced here, and links only with http(s) or mailto targets.
//
// Supported: headings (#), paragraphs, line breaks, bullet / numbered / task lists (- [ ] / - [x]), quotes (>),
// horizontal rules (---), fenced code blocks (```), inline code, bold, italic, strikethrough and [links](https://...).

const HTML_ESCAPES: Record<string, string> = {
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    '\'': '&#39;'
};

export function escapeHtml(text: string): string {
    return text.replace(/[&<>"']/g, ch => HTML_ESCAPES[ch] as string);
}

const SAFE_LINK_PATTERN = /^(https?:\/\/|mailto:)/i;
const PLACEHOLDER_PREFIX = '\u0000';
const PLACEHOLDER_PATTERN = /\u0000(\d+)\u0000/g;

// Applies inline formatting to one already-escaped line
function renderInline(escaped: string): string {
    const codeSpans: string[] = [];

    // inline code first, its content is not formatted further
    let text = escaped.replace(/`([^`]+)`/g, (_, code: string) => {
        codeSpans.push(`<code>${code}</code>`);
        return `${PLACEHOLDER_PREFIX}${codeSpans.length - 1}${PLACEHOLDER_PREFIX}`;
    });

    text = text.replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, (match: string, label: string, url: string) => {
        if (!SAFE_LINK_PATTERN.test(url)) {
            return match;
        }

        return `<a href="${url}" target="_blank" rel="noopener noreferrer">${label}</a>`;
    });

    text = text
        .replace(/\*\*(?=\S)(.+?)\*\*/g, '<strong>$1</strong>')
        .replace(/__(?=\S)(.+?)__/g, '<strong>$1</strong>')
        .replace(/~~(?=\S)(.+?)~~/g, '<del>$1</del>')
        .replace(/(^|[^*\w])\*(?=\S)([^*]+?)\*(?!\w)/g, '$1<em>$2</em>')
        .replace(/(^|[^_\w])_(?=\S)([^_]+?)_(?!\w)/g, '$1<em>$2</em>');

    return text.replace(PLACEHOLDER_PATTERN, (_, index: string) => codeSpans[parseInt(index, 10)] ?? '');
}

interface ListState {
    readonly ordered: boolean;
    readonly items: string[];
}

export function renderMarkdown(source: string | null | undefined): string {
    if (!source) {
        return '';
    }

    const lines = escapeHtml(source.replace(/\r\n?/g, '\n')).split('\n');
    const html: string[] = [];
    let paragraph: string[] = [];
    let quote: string[] = [];
    let list: ListState | null = null;
    let codeLines: string[] | null = null;

    const flushParagraph = (): void => {
        if (paragraph.length) {
            html.push(`<p>${paragraph.map(renderInline).join('<br>')}</p>`);
            paragraph = [];
        }
    };

    const flushQuote = (): void => {
        if (quote.length) {
            html.push(`<blockquote>${quote.map(renderInline).join('<br>')}</blockquote>`);
            quote = [];
        }
    };

    const flushList = (): void => {
        if (list) {
            const tag = list.ordered ? 'ol' : 'ul';
            html.push(`<${tag}>${list.items.join('')}</${tag}>`);
            list = null;
        }
    };

    const flushAll = (): void => {
        flushParagraph();
        flushQuote();
        flushList();
    };

    for (const line of lines) {
        if (codeLines) {
            if (/^\s*```/.test(line)) {
                html.push(`<pre><code>${codeLines.join('\n')}</code></pre>`);
                codeLines = null;
            } else {
                codeLines.push(line);
            }

            continue;
        }

        if (/^\s*```/.test(line)) {
            flushAll();
            codeLines = [];
            continue;
        }

        if (!line.trim()) {
            flushAll();
            continue;
        }

        const heading = /^\s{0,3}(#{1,6})\s+(.*?)\s*#*\s*$/.exec(line);

        if (heading) {
            flushAll();
            const level = Math.min((heading[1] as string).length + 1, 6);
            html.push(`<h${level}>${renderInline(heading[2] as string)}</h${level}>`);
            continue;
        }

        if (/^\s{0,3}([-*_])(\s*\1){2,}\s*$/.test(line)) {
            flushAll();
            html.push('<hr>');
            continue;
        }

        const quoteLine = /^\s{0,3}&gt;\s?(.*)$/.exec(line);

        if (quoteLine) {
            flushParagraph();
            flushList();
            quote.push(quoteLine[1] as string);
            continue;
        }

        const bullet = /^\s*[-*+]\s+(.*)$/.exec(line);
        const numbered = bullet ? null : /^\s*\d+[.)]\s+(.*)$/.exec(line);

        if (bullet || numbered) {
            const ordered = !!numbered;
            let content = ((bullet ?? numbered) as RegExpExecArray)[1] as string;
            let itemHtml: string;

            flushParagraph();
            flushQuote();

            if (list && list.ordered !== ordered) {
                flushList();
            }

            if (!list) {
                list = { ordered: ordered, items: [] };
            }

            const task = /^\[([ xX])\]\s+(.*)$/.exec(content);

            if (task) {
                const checked = (task[1] as string).toLowerCase() === 'x';
                content = task[2] as string;
                itemHtml = `<li class="md-task"><input type="checkbox" disabled${checked ? ' checked' : ''}> ${renderInline(content)}</li>`;
            } else {
                itemHtml = `<li>${renderInline(content)}</li>`;
            }

            list.items.push(itemHtml);
            continue;
        }

        flushQuote();
        flushList();
        paragraph.push(line.trim());
    }

    if (codeLines) {
        html.push(`<pre><code>${codeLines.join('\n')}</code></pre>`);
    }

    flushAll();

    return html.join('');
}

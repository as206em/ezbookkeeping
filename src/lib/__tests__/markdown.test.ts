import { describe, expect, test } from 'vitest';

import { escapeHtml, renderMarkdown } from '@/lib/markdown.ts';

describe('renderMarkdown', () => {
    test('renders nothing for empty text', () => {
        expect(renderMarkdown('')).toBe('');
        expect(renderMarkdown(null)).toBe('');
        expect(renderMarkdown('  \n \n')).toBe('');
    });

    test('renders headings, paragraphs and line breaks', () => {
        expect(renderMarkdown('# My plan\nSave more\nSpend less\n\nThen relax')).toBe('<h2>My plan</h2><p>Save more<br>Spend less</p><p>Then relax</p>');
        expect(renderMarkdown('### Small ###')).toBe('<h4>Small</h4>');
    });

    test('renders lists and task lists', () => {
        expect(renderMarkdown('- one\n* two\n1. first\n2) second')).toBe('<ul><li>one</li><li>two</li></ul><ol><li>first</li><li>second</li></ol>');
        expect(renderMarkdown('- [ ] open\n- [x] done')).toBe('<ul><li class="md-task"><input type="checkbox" disabled> open</li><li class="md-task"><input type="checkbox" disabled checked> done</li></ul>');
    });

    test('renders quotes, rules and code', () => {
        expect(renderMarkdown('> keep going\n> really')).toBe('<blockquote>keep going<br>really</blockquote>');
        expect(renderMarkdown('a\n\n---\n\nb')).toBe('<p>a</p><hr><p>b</p>');
        expect(renderMarkdown('```\n**not bold** <b>\n```')).toBe('<pre><code>**not bold** &lt;b&gt;</code></pre>');
    });

    test('renders inline formatting', () => {
        expect(renderMarkdown('**bold** and *italic* and _also_ and ~~gone~~ and `a*b*c`')).toBe('<p><strong>bold</strong> and <em>italic</em> and <em>also</em> and <del>gone</del> and <code>a*b*c</code></p>');
        expect(renderMarkdown('2 * 3 * 4 and snake_case_name')).toBe('<p>2 * 3 * 4 and snake_case_name</p>');
    });

    test('renders only safe links', () => {
        expect(renderMarkdown('[bank](https://example.com/a?b=1&c=2)')).toBe('<p><a href="https://example.com/a?b=1&amp;c=2" target="_blank" rel="noopener noreferrer">bank</a></p>');
        expect(renderMarkdown('[x](javascript:alert(1))')).toBe('<p>[x](javascript:alert(1))</p>');
        expect(renderMarkdown('[x](data:text/html,hi)')).toBe('<p>[x](data:text/html,hi)</p>');
    });

    test('never outputs markup typed by the user', () => {
        const html = renderMarkdown('<img src=x onerror="alert(1)">\n# <script>alert(1)</script>\n- [a](https://x.y/" onmouseover="alert(1))');

        expect(html).not.toContain('<img');
        expect(html).not.toContain('<script');
        expect(html).not.toContain('" onmouseover');
        expect(html).toContain('&lt;img src=x onerror=&quot;alert(1)&quot;&gt;');
    });

    test('escapes html', () => {
        expect(escapeHtml(`<a href="x">'&'</a>`)).toBe('&lt;a href=&quot;x&quot;&gt;&#39;&amp;&#39;&lt;/a&gt;');
    });
});

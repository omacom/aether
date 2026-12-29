import {afterEach, expect, test, vi} from 'vitest';
import {mount, unmount} from 'svelte';
import Rail from '../src/lib/components/layout/Rail.svelte';

vi.mock('../bindings/aether/app', () => ({}));

let rail: ReturnType<typeof mount> | undefined;
afterEach(() => {
    if (rail) unmount(rail);
    document.body.innerHTML = '';
});

// jsdom has no layout, so this holds the rule: a label wraps at 62 px between
// words only, and a word that is longer widens the rail.
test('a long rail label is not cut', () => {
    rail = mount(Rail, {target: document.body});
    const nav = document.querySelector('nav')!;
    expect(nav.className).toContain('min-w-[68px]');
    expect(nav.className).not.toMatch(/(^| )w-\[/);
    for (const label of ['Editor', 'Wallpapers', 'Library']) {
        const span = [...nav.querySelectorAll('span')].find(
            item => item.textContent === label
        )!;
        for (const rule of ['max-w-[62px]', 'min-w-min', 'break-keep']) {
            expect(span.className).toContain(rule);
        }
        expect(span.parentElement!.className).not.toMatch(/(^| )w-\[/);
    }
});

import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import UsedFor from '../src/lib/components/color-picker/UsedFor.svelte';
import {PALETTE_TEMPLATE_VARIABLES} from '../src/lib/constants/colors';
import {render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({
    GetTemplateColors: vi.fn().mockResolvedValue({
        kitty: ['red', 'background'],
        btop: ['red'],
        waybar: ['background'],
        hyprland: ['accent'],
    }),
}));

const tags = (t: HTMLElement) =>
    [...t.querySelectorAll('[data-used-for-tag]')].map(e => e.textContent);

beforeEach(() => {});

test('AC-E.40: color 1 shows btop and kitty in that order', async () => {
    const {target} = render(UsedFor, {index: 1});
    await settle();
    expect(target.textContent).toContain('Used for');
    expect(tags(target)).toEqual(['btop', 'kitty']);
});

test('AC-E.40: color 0 shows kitty and waybar', async () => {
    const {target} = render(UsedFor, {index: 0});
    await settle();
    expect(tags(target)).toEqual(['kitty', 'waybar']);
});

test('AC-E.40: no app uses the color, the block does not show', async () => {
    const {target} = render(UsedFor, {index: 3});
    await settle();
    expect(target.querySelector('[data-inspector-used-for]')).toBeNull();
    expect(target.textContent).not.toContain('Used for');
});

test('an extended color uses the variable of its own key', async () => {
    const {target} = render(UsedFor, {index: 4, extKey: 'accent'});
    await settle();
    expect(tags(target)).toEqual(['hyprland']);
});

test('the map has 1 entry for each of the 16 palette slots', () => {
    expect(PALETTE_TEMPLATE_VARIABLES).toHaveLength(16);
});

import {expect, test, vi} from 'vitest';
import {
    initKeyboardShortcuts,
    registerShortcut,
} from '../src/lib/utils/keyboard';

// metaKey is the Super key, which belongs to the compositor.
test('a key press with Super starts no shortcut', () => {
    const plain = vi.fn();
    const control = vi.fn();
    const shifted = vi.fn();
    registerShortcut('s', plain);
    registerShortcut('ctrl+s', control);
    registerShortcut('shift+c', shifted);
    initKeyboardShortcuts();

    for (const init of [
        {key: 's', metaKey: true},
        {key: 's', metaKey: true, ctrlKey: true},
        {key: 'C', metaKey: true, shiftKey: true},
    ]) {
        const event = new KeyboardEvent('keydown', {
            ...init,
            bubbles: true,
            cancelable: true,
        });
        document.body.dispatchEvent(event);
        expect(event.defaultPrevented).toBe(false);
    }
    expect(plain).not.toHaveBeenCalled();
    expect(control).not.toHaveBeenCalled();
    expect(shifted).not.toHaveBeenCalled();

    document.body.dispatchEvent(
        new KeyboardEvent('keydown', {key: 's', ctrlKey: true, bubbles: true})
    );
    expect(control).toHaveBeenCalledTimes(1);
});

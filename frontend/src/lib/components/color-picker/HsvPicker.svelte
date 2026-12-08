<script lang="ts">
    import {untrack} from 'svelte';
    import {hexToHsv, hsvToHex} from '$lib/utils/color';
    import {clamp} from '$lib/utils/math';

    let {
        value,
        onchange,
        oncommit,
    }: {
        value: string;
        onchange: (hex: string) => void;
        oncommit: () => void;
    } = $props();

    let hsv = $state(untrack(() => hexToHsv(value)));
    let emitted = '';

    $effect(() => {
        const hex = value.toLowerCase();
        if (hex === emitted) return;
        const next = hexToHsv(hex);
        // Grey has no hue and black no saturation: keep the previous ones.
        // untrack keeps this effect from depending on the state it writes.
        const prev = untrack(() => hsv);
        hsv = {h: next.s && next.v ? next.h : prev.h, s: next.v ? next.s : prev.s, v: next.v};
    });

    function emit() {
        emitted = hsvToHex(hsv.h, hsv.s, hsv.v);
        onchange(emitted);
    }

    function drag(update: (x: number, y: number) => void) {
        return (e: PointerEvent) => {
            const el = e.currentTarget as HTMLElement;
            el.setPointerCapture?.(e.pointerId);
            const rect = el.getBoundingClientRect();
            const move = (ev: PointerEvent) => {
                update(clamp((ev.clientX - rect.left) / rect.width, 0, 1), clamp((ev.clientY - rect.top) / rect.height, 0, 1));
                emit();
            };
            const up = () => {
                el.removeEventListener('pointermove', move);
                el.removeEventListener('pointerup', up);
                el.removeEventListener('pointercancel', up);
                oncommit();
            };
            el.addEventListener('pointermove', move);
            el.addEventListener('pointerup', up);
            el.addEventListener('pointercancel', up);
            move(e);
        };
    }

    const onArea = drag((x, y) => (hsv = {...hsv, s: x * 100, v: (1 - y) * 100}));
    const onHue = drag(x => (hsv = {...hsv, h: x * 360}));

    function nudge(e: KeyboardEvent, ch: 's' | 'v' | 'h') {
        const step = e.shiftKey ? 10 : 1;
        const dir = {ArrowRight: 1, ArrowUp: 1, ArrowLeft: -1, ArrowDown: -1}[e.key];
        if (!dir) return;
        e.preventDefault();
        if (ch === 'h') hsv = {...hsv, h: clamp(hsv.h + dir * step, 0, 360)};
        else if (e.key === 'ArrowUp' || e.key === 'ArrowDown') hsv = {...hsv, v: clamp(hsv.v + dir * step, 0, 100)};
        else hsv = {...hsv, s: clamp(hsv.s + dir * step, 0, 100)};
        emit();
        oncommit();
    }
</script>

<div class="flex flex-col gap-2" data-hsv-picker>
    <div
        class="relative h-36 cursor-crosshair touch-none outline-none focus-visible:ring-1 focus-visible:ring-[var(--color-accent)]"
        style:background="linear-gradient(to top, #000, transparent), linear-gradient(to right, #fff, {hsvToHex(hsv.h, 100, 100)})"
        role="slider"
        tabindex="0"
        aria-label="Saturation and brightness"
        aria-valuenow={Math.round(hsv.s)}
        aria-valuetext="saturation {Math.round(hsv.s)}%, brightness {Math.round(hsv.v)}%"
        onpointerdown={onArea}
        onkeydown={e => nudge(e, 's')}
    >
        <span
            class="pointer-events-none absolute h-3 w-3 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-white shadow-[0_0_0_1px_rgba(0,0,0,0.5)]"
            style:left="{hsv.s}%"
            style:top="{100 - hsv.v}%"
            style:background-color={value}
        ></span>
    </div>
    <div
        class="relative h-3 cursor-pointer touch-none outline-none focus-visible:ring-1 focus-visible:ring-[var(--color-accent)]"
        style:background="linear-gradient(to right, #f00, #ff0, #0f0, #0ff, #00f, #f0f, #f00)"
        role="slider"
        tabindex="0"
        aria-label="Hue"
        aria-valuemin={0}
        aria-valuemax={360}
        aria-valuenow={Math.round(hsv.h)}
        onpointerdown={onHue}
        onkeydown={e => nudge(e, 'h')}
    >
        <span
            class="pointer-events-none absolute top-1/2 h-4 w-1.5 -translate-x-1/2 -translate-y-1/2 border border-white shadow-[0_0_0_1px_rgba(0,0,0,0.5)]"
            style:left="{(hsv.h / 360) * 100}%"
        ></span>
    </div>
</div>

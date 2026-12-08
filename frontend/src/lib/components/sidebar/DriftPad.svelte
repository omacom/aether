<script lang="ts">
    import {
        checkpoint,
        endGesture,
        getBaseColors,
        getShift,
        updateShift,
    } from '$lib/stores/editor.svelte';
    import {getActiveGroup, getPadPlane, setPadPlane, type PadPlane} from '$lib/stores/ui.svelte';
    import {
        GROUP_KEYS,
        hexToOKLab,
        hexToRGB,
        isHexColor,
        okLabToHexGamutSafe,
        oklchToOKLab,
    } from '$lib/utils/oklab-shift';
    import {clamp} from '$lib/utils/math';
    import Segmented from '$lib/components/shared/Segmented.svelte';

    const GRID_W = 66;
    const GRID_H = 50;
    const SNAP_PX = 4;

    type Axes = {xKey: 'chromaScale' | 'shiftA'; yKey: 'lightness' | 'shiftB'; xMax: number; yMax: number; xStep: number; yStep: number};

    const PLANES: Record<PadPlane, Axes> = {
        tone: {xKey: 'chromaScale', yKey: 'lightness', xMax: 1, yMax: 0.25, xStep: 0.01, yStep: 0.005},
        tint: {xKey: 'shiftA', yKey: 'shiftB', xMax: 0.12, yMax: 0.12, xStep: 0.002, yStep: 0.002},
    };

    const HINTS: Record<PadPlane, {top: string; bottom: string; left: string; right: string}> = {
        tone: {top: 'Light', bottom: 'Dark', left: 'Soft', right: 'Vivid'},
        tint: {top: 'Warm', bottom: 'Cool', left: 'Green', right: 'Red'},
    };

    const PLANE_OPTIONS = [
        {value: 'tone' as const, label: 'Tone', title: 'Lightness × Chroma', icon: 'contrast' as const},
        {value: 'tint' as const, label: 'Tint', title: 'OKLab a × b', icon: 'palette' as const},
    ];

    let plane = $derived(getPadPlane());
    let group = $derived(getActiveGroup());
    let axes = $derived(PLANES[plane]);
    let shift = $derived(getShift(group));
    let xv = $derived(shift[axes.xKey] ?? 0);
    let yv = $derived(shift[axes.yKey] ?? 0);
    let px = $derived(clamp((xv / axes.xMax + 1) / 2, 0, 1));
    let py = $derived(clamp((1 - yv / axes.yMax) / 2, 0, 1));

    let canvas = $state<HTMLCanvasElement | null>(null);
    let pad = $state<HTMLDivElement | null>(null);
    let dragging = $state(false);

    let reference = $derived.by(() => {
        const base = getBaseColors();
        let L = 0, A = 0, B = 0, C = 0, n = 0;
        for (const key of GROUP_KEYS[group]) {
            const hex = base[key];
            if (!isHexColor(hex)) continue;
            const lab = hexToOKLab(hex);
            L += lab.L;
            A += lab.A;
            B += lab.B;
            C += Math.hypot(lab.A, lab.B);
            n++;
        }
        if (!n) return {L: 0.6, C: 0.08, H: 60};
        return {
            L: L / n,
            C: C / n,
            H: (Math.atan2(B / n, A / n) * 180) / Math.PI,
        };
    });

    function fieldColor(fx: number, fy: number): string {
        const x = fx * 2 - 1;
        const y = 1 - fy * 2;
        if (plane === 'tint') {
            return okLabToHexGamutSafe({L: 0.7, A: x * 0.19, B: y * 0.19});
        }
        const refC = clamp(reference.C * 1.3, 0.05, 0.14);
        return okLabToHexGamutSafe(
            oklchToOKLab({
                L: clamp(0.6 + y * 0.32, 0.12, 0.96),
                C: refC * (1 + x),
                H: reference.H,
            })
        );
    }

    $effect(() => {
        const ctx = canvas?.getContext('2d');
        if (!ctx) return;
        void plane;
        void reference;
        const img = ctx.createImageData(GRID_W, GRID_H);
        for (let j = 0; j < GRID_H; j++) {
            for (let i = 0; i < GRID_W; i++) {
                const {r, g, b} = hexToRGB(fieldColor(i / (GRID_W - 1), j / (GRID_H - 1)));
                const o = (j * GRID_W + i) * 4;
                img.data[o] = r;
                img.data[o + 1] = g;
                img.data[o + 2] = b;
                img.data[o + 3] = 255;
            }
        }
        ctx.putImageData(img, 0, 0);
    });

    const snapRound = (v: number, step: number) => Math.round(v / step) * step;

    function valuesAt(e: PointerEvent): Record<string, number> {
        const rect = pad!.getBoundingClientRect();
        const dx = e.clientX - rect.left;
        const dy = e.clientY - rect.top;
        let fx = clamp(dx / rect.width, 0, 1);
        let fy = clamp(dy / rect.height, 0, 1);
        if (Math.abs(dx - rect.width / 2) < SNAP_PX) fx = 0.5;
        if (Math.abs(dy - rect.height / 2) < SNAP_PX) fy = 0.5;
        const x = snapRound((fx * 2 - 1) * axes.xMax, axes.xStep);
        const y = snapRound((1 - fy * 2) * axes.yMax, axes.yStep);
        return {[axes.xKey]: Number(x.toFixed(4)) || 0, [axes.yKey]: Number(y.toFixed(4)) || 0};
    }

    function onpointerdown(e: PointerEvent) {
        if (e.button !== 0 || !pad) return;
        pad.setPointerCapture?.(e.pointerId);
        dragging = true;
        checkpoint();
        updateShift(group, valuesAt(e));
    }

    function onpointermove(e: PointerEvent) {
        if (dragging) updateShift(group, valuesAt(e));
    }

    function stop(e: PointerEvent) {
        if (!dragging) return;
        dragging = false;
        pad?.releasePointerCapture?.(e.pointerId);
        endGesture();
    }

    function reset() {
        if (!xv && !yv) return;
        checkpoint();
        updateShift(group, {[axes.xKey]: 0, [axes.yKey]: 0});
    }

    function onkeydown(e: KeyboardEvent) {
        const big = e.shiftKey ? 5 : 1;
        let dx = 0;
        let dy = 0;
        if (e.key === 'ArrowLeft') dx = -1;
        else if (e.key === 'ArrowRight') dx = 1;
        else if (e.key === 'ArrowUp') dy = 1;
        else if (e.key === 'ArrowDown') dy = -1;
        else if (e.key === '0' || e.key === 'Delete') return reset();
        else return;
        e.preventDefault();
        checkpoint(`pad:${group}:${plane}`);
        updateShift(group, {
            [axes.xKey]: Number(clamp(xv + dx * axes.xStep * 5 * big, -axes.xMax, axes.xMax).toFixed(4)),
            [axes.yKey]: Number(clamp(yv + dy * axes.yStep * 2 * big, -axes.yMax, axes.yMax).toFixed(4)),
        });
    }

    const sign = (v: number, digits: number) => `${v > 0 ? '+' : v < 0 ? '−' : '±'}${Math.abs(v).toFixed(digits)}`;

    let readout = $derived(
        plane === 'tone'
            ? [`L ${sign(yv, 2)}`, `C ${sign(Math.round(xv * 100), 0)}%`]
            : [`a ${sign(xv, 3)}`, `b ${sign(yv, 3)}`]
    );
    let hints = $derived(HINTS[plane]);
</script>

<div class="flex flex-col gap-1.5">
    <div class="flex items-center justify-between gap-2">
        <Segmented options={PLANE_OPTIONS} value={plane} onchange={setPadPlane} size="sm" label="Drift plane" />
        <span class="font-mono text-[10.5px] tabular-nums {xv || yv ? 'text-fg-primary' : 'text-fg-dimmed'}" data-part="readout">
            {readout[0]}&nbsp;&nbsp;{readout[1]}
        </span>
    </div>

    <div
        bind:this={pad}
        class="border-border relative aspect-[264/200] w-full cursor-crosshair touch-none overflow-hidden border select-none"
        role="slider"
        tabindex="0"
        aria-label="{plane === 'tone' ? 'Tone' : 'Tint'} drift"
        aria-valuetext={readout.join(' ')}
        aria-valuenow={xv}
        data-plane={plane}
        {onpointerdown}
        {onpointermove}
        onpointerup={stop}
        onpointercancel={stop}
        ondblclick={reset}
        {onkeydown}
    >
        <canvas bind:this={canvas} width={GRID_W} height={GRID_H} class="absolute inset-0 h-full w-full" aria-hidden="true"></canvas>

        <svg class="pointer-events-none absolute inset-0 h-full w-full" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
            <line x1="50" y1="0" x2="50" y2="100" stroke="rgba(0,0,0,0.35)" stroke-width="1" vector-effect="non-scaling-stroke" />
            <line x1="0" y1="50" x2="100" y2="50" stroke="rgba(0,0,0,0.35)" stroke-width="1" vector-effect="non-scaling-stroke" />
            <line x1="50" y1="0" x2="50" y2="100" stroke="rgba(255,255,255,0.35)" stroke-width="1" stroke-dasharray="2 3" vector-effect="non-scaling-stroke" />
            <line x1="0" y1="50" x2="100" y2="50" stroke="rgba(255,255,255,0.35)" stroke-width="1" stroke-dasharray="2 3" vector-effect="non-scaling-stroke" />
            <line x1="50" y1="50" x2={px * 100} y2={py * 100} stroke="#000" stroke-width="3" vector-effect="non-scaling-stroke" />
            <line x1="50" y1="50" x2={px * 100} y2={py * 100} stroke="#fff" stroke-width="1.5" vector-effect="non-scaling-stroke" />
        </svg>

        <span class="pad-hint left-1/2 top-1 -translate-x-1/2">{hints.top}</span>
        <span class="pad-hint bottom-1 left-1/2 -translate-x-1/2">{hints.bottom}</span>
        <span class="pad-hint left-1 top-1/2 -translate-y-1/2">{hints.left}</span>
        <span class="pad-hint right-1 top-1/2 -translate-y-1/2">{hints.right}</span>

        <span
            class="pointer-events-none absolute h-3 w-3 -translate-x-1/2 -translate-y-1/2 border-2 border-white bg-black shadow-[0_0_0_1px_#000] {dragging
                ? 'scale-125'
                : ''} transition-transform duration-75"
            style:left="{px * 100}%"
            style:top="{py * 100}%"
            data-part="puck"
        ></span>
    </div>
</div>

<style>
    .pad-hint {
        position: absolute;
        pointer-events: none;
        padding: 0 3px;
        font-size: 9px;
        font-weight: 600;
        letter-spacing: 0.08em;
        text-transform: uppercase;
        color: #fff;
        background: rgba(0, 0, 0, 0.38);
        line-height: 13px;
    }
</style>

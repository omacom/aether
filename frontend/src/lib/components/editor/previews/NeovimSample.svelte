<script lang="ts">
    import {getPalette} from '$lib/stores/theme.svelte';
    import {contrastInk, mixColors} from '$lib/utils/color';

    let p = $derived(getPalette());
    let comment = $derived(mixColors(p[8], p[7], 0.38));
    let lines = $derived.by(() => {
        const K = p[5];
        const F = p[4];
        const S = p[2];
        const N = p[3];
        const T = p[6];
        const X = p[7];
        const Cm = comment;
        const code: [string, string][][] = [
            [[Cm, '// Package theme writes palettes into app templates.']],
            [
                [K, 'package'],
                [X, ' theme'],
            ],
            [[X, '']],
            [
                [K, 'import'],
                [X, ' ('],
                [S, '"fmt"'],
                [X, ')'],
            ],
            [[X, '']],
            [
                [K, 'func'],
                [X, ' (a *'],
                [T, 'Applier'],
                [X, ') '],
                [F, 'Apply'],
                [X, '(p '],
                [T, 'Palette'],
                [X, ') '],
                [T, 'error'],
                [X, ' {'],
            ],
            [
                [X, '  '],
                [K, 'for'],
                [X, ' i, app := '],
                [K, 'range'],
                [X, ' a.targets {'],
            ],
            [
                [X, '    '],
                [K, 'if'],
                [X, ' err := app.'],
                [F, 'Write'],
                [X, '(p, i*'],
                [N, '16'],
                [X, '); err != '],
                [K, 'nil'],
                [X, ' {'],
            ],
            [
                [X, '      '],
                [K, 'return'],
                [X, ' fmt.'],
                [F, 'Errorf'],
                [X, '('],
                [S, '"%s: %w"'],
                [X, ', app.Name, err)'],
            ],
            [[X, '    }']],
            [[X, '  }']],
            [
                [X, '  '],
                [K, 'return'],
                [X, ' '],
                [K, 'nil'],
            ],
            [[X, '}']],
        ];
        return code;
    });
</script>

<!-- A static sample. The text is fixed and the colors follow the palette. -->
<div
    class="border-border box-border flex h-[330px] flex-col overflow-hidden border font-mono text-[12.5px] leading-[1.7]"
    style:background-color={p[0]}
    style:color={p[7]}
    data-preview-sample="neovim"
    data-sample-window
>
    <div class="flex flex-1 flex-col overflow-hidden py-3">
        {#each lines as parts, i}
            {@const current = i === 7}
            <div
                class="flex"
                style:background-color={current
                    ? mixColors(p[0], p[7], 0.06)
                    : 'transparent'}
            >
                <span
                    class="w-11 shrink-0 pr-3.5 text-right"
                    style:color={current ? p[7] : comment}>{i + 1}</span
                >
                <span class="whitespace-pre"
                    >{#each parts as [color, text]}<span style:color
                            >{text}</span
                        >{/each}</span
                >
            </div>
        {/each}
    </div>
    <div
        class="flex h-6 items-center text-[11.5px]"
        style:background-color={p[8]}
    >
        <span
            class="flex h-full items-center px-2.5 font-semibold"
            style:background-color={p[4]}
            style:color={contrastInk(p[4])}>NORMAL</span
        >
        <span class="px-2.5" style:color={p[7]}>internal/theme/apply.go</span>
        <span class="flex-1"></span>
        <span class="px-2.5" style:color={p[7]}>go · utf-8</span>
        <span
            class="flex h-full items-center px-2.5"
            style:background-color={p[5]}
            style:color={contrastInk(p[5])}>6:14</span
        >
    </div>
</div>

<script lang="ts">
    import {onMount} from 'svelte';
    import {
        clearAppOverrides,
        endGesture,
        getAppOverrides,
        getColors,
        getHandWrittenApps,
        setAppOverride,
    } from '$lib/stores/editor.svelte';
    import {keyLabel} from '$lib/constants/palette-keys';
    import {contrastInk, isValidHex} from '$lib/utils/color';
    import HsvPicker from '$lib/components/color-picker/HsvPicker.svelte';
    import AppLogo from '$lib/components/shared/AppLogo.svelte';
    import Icon from '$lib/components/shared/Icon.svelte';
    import type {omarchy} from '../../../../wailsjs/go/models';

    let {loadApps}: {loadApps?: () => Promise<omarchy.OverrideApp[]>} = $props();

    let apps = $state<omarchy.OverrideApp[]>([]);
    let appId = $state('');
    let key = $state('');
    let hexInput = $state('');

    onMount(async () => {
        try {
            const load = loadApps ?? (async () => (await import('../../../../wailsjs/go/main/App')).ListOverrideApps());
            apps = (await load()) ?? [];
        } catch {
            apps = [];
        }
    });

    let overrides = $derived(getAppOverrides());
    let handWritten = $derived(new Set(getHandWrittenApps()));
    let colors = $derived(getColors());
    let app = $derived(apps.find(a => a.id === appId));
    let appKeys = $derived(app?.keys ?? []);
    let own = $derived(overrides[appId] ?? {});
    let blocked = $derived(handWritten.has(appId));
    let total = $derived(Object.values(overrides).reduce((n, o) => n + Object.keys(o).length, 0));
    let value = $derived(key ? (own[key] ?? colors[key] ?? '#000000') : '');

    $effect(() => {
        if (!appId && apps.length) appId = (apps.find(a => overrides[a.id]) ?? apps.find(a => !handWritten.has(a.id)) ?? apps[0]).id;
    });
    $effect(() => {
        if (key && !appKeys.includes(key)) key = '';
    });
    $effect(() => {
        hexInput = value;
    });

    function pickApp(id: string) {
        appId = id;
        key = '';
    }

    function set(hex: string) {
        if (blocked || !key) return;
        setAppOverride(appId, key, hex);
    }

    function onHex(raw: string) {
        hexInput = raw;
        const v = raw.startsWith('#') ? raw : `#${raw}`;
        if (isValidHex(v)) {
            set(v);
            endGesture();
        }
    }
</script>

{#if apps.length}
    <section class="flex flex-col gap-2.5" aria-label="App overrides" data-app-overrides>
        <div class="flex items-baseline justify-between">
            <span class="text-fg-dimmed text-[10px] font-semibold uppercase tracking-[0.14em]">App overrides</span>
            {#if total}
                <span class="text-accent font-mono text-[10.5px]" title="Written into the theme folder on save">{total}</span>
            {/if}
        </div>

        <div class="flex flex-wrap gap-[2px]" role="radiogroup" aria-label="App">
            {#each apps as a (a.id)}
                {@const count = Object.keys(overrides[a.id] ?? {}).length}
                <button
                    type="button"
                    role="radio"
                    aria-checked={appId === a.id}
                    class="relative flex h-7 items-center gap-1 border px-2 text-[11px] font-medium transition-colors {appId === a.id
                        ? 'border-accent bg-accent-muted text-fg-primary'
                        : 'border-border text-fg-dimmed hover:text-fg-primary'} {handWritten.has(a.id) ? 'line-through decoration-1' : ''}"
                    title={handWritten.has(a.id) ? `This theme ships its own ${a.file}` : a.file}
                    onclick={() => pickApp(a.id)}
                    data-app={a.id}
                >
                    <AppLogo app={a.id} muted={appId !== a.id} />
                    {a.label}
                    {#if count}<span class="text-accent ml-1 font-mono text-[10px]">{count}</span>{/if}
                </button>
            {/each}
        </div>

        {#if app}
            {#if blocked}
                <p class="text-fg-dimmed border-border flex items-center gap-2 border px-2.5 py-2 text-[11.5px]" data-part="hand-written">
                    <Icon name="pin" size="h-3 w-3" />Theme ships its own <span class="text-fg-secondary font-mono">{app.file}</span>
                </p>
            {:else}
                <div class="grid grid-cols-6 gap-[3px]">
                    {#each appKeys as k (k)}
                        {@const hex = own[k] ?? colors[k] ?? '#000000'}
                        <button
                            type="button"
                            class="relative flex h-11 min-w-0 flex-col justify-end p-1 text-left {key === k
                                ? 'outline-accent z-[1] outline-2 outline-offset-1'
                                : 'outline-border outline outline-1 -outline-offset-1 hover:outline-border-focus'}"
                            style:background-color={hex}
                            style:color={contrastInk(hex)}
                            aria-pressed={key === k}
                            title="{k} {hex}{own[k] ? ' (override)' : ''}"
                            onclick={() => (key = key === k ? '' : k)}
                            data-override-key={k}
                        >
                            <span class="truncate text-[9.5px] font-medium leading-tight">{keyLabel(k)}</span>
                            {#if own[k]}
                                <span class="bg-accent absolute right-1 top-1 h-1.5 w-1.5 shadow-[0_0_0_1px_var(--color-bg-primary)]" data-part="overridden"></span>
                            {/if}
                        </button>
                    {/each}
                </div>

                {#if key}
                    <div class="border-border flex gap-3 border p-2.5" data-part="override-editor">
                        <div class="w-[220px] shrink-0">
                            <HsvPicker {value} onchange={set} oncommit={endGesture} />
                        </div>
                        <div class="flex min-w-0 flex-1 flex-col gap-2">
                            <div class="text-fg-primary text-[12px] font-semibold">{app.label} · {keyLabel(key)}</div>
                            <div class="text-fg-dimmed flex items-center gap-1.5 font-mono text-[10.5px]" title="Palette color">
                                <span class="border-border h-3 w-3 border" style:background-color={colors[key]}></span>{colors[key]}
                            </div>
                            <input
                                type="text"
                                class="text-fg-primary bg-bg-primary border-border focus:border-accent h-7 w-28 border px-2 font-mono text-[12px] uppercase outline-none"
                                value={hexInput}
                                oninput={e => onHex(e.currentTarget.value)}
                                onblur={() => (hexInput = value)}
                                maxlength={7}
                                spellcheck={false}
                                aria-label="Override hex"
                            />
                            <div class="mt-auto flex gap-1">
                                <button
                                    type="button"
                                    class="border-border text-fg-secondary hover:text-fg-primary hover:bg-bg-hover flex h-7 items-center gap-1.5 border px-2.5 text-[11.5px] disabled:opacity-35"
                                    disabled={!own[key]}
                                    onclick={() => setAppOverride(appId, key, null)}
                                    title="Use the palette color"
                                    data-part="reset-key"><Icon name="reset" size="h-3 w-3" />Reset</button
                                >
                                <button
                                    type="button"
                                    class="border-border text-fg-secondary hover:text-fg-primary hover:bg-bg-hover flex h-7 items-center gap-1.5 border px-2.5 text-[11.5px] disabled:opacity-35"
                                    disabled={!overrides[appId]}
                                    onclick={() => clearAppOverrides(appId)}
                                    title="Remove every {app.label} override"><Icon name="trash" size="h-3 w-3" />Clear {app.label}</button
                                >
                            </div>
                        </div>
                    </div>
                {/if}
            {/if}
        {/if}
    </section>
{/if}

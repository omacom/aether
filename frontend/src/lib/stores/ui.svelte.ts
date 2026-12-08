import type {GroupName} from '$lib/utils/oklab-shift';

export type PreviewTab = 'desktop' | 'terminal' | 'neovim';
export type PadPlane = 'tone' | 'tint';
export const COLOR_MODELS = ['oklch', 'hsl', 'rgb'] as const;
export type ColorModel = (typeof COLOR_MODELS)[number];
export type ToastAction = {label: string; run: () => void};

let selectedKey = $state('background');
let activeGroup = $state<GroupName>('all');
let padPlane = $state<PadPlane>('tone');
let previewTab = $state<PreviewTab>('desktop');
let colorModel = $state<ColorModel>('oklch');
let auditOpen = $state(false);
let keymapOpen = $state(false);
let liveEnabled = $state(false);
let livePending = $state(false);
let livePreviewUsed = $state(false);
let mcpPulse = $state(0);

let toastMessage = $state('');
let toastVisible = $state(false);
let toastAction = $state<ToastAction | null>(null);

export const getSelectedKey = () => selectedKey;
export const setSelectedKey = (key: string) => (selectedKey = key);

export const getActiveGroup = () => activeGroup;
export const setActiveGroup = (g: GroupName) => (activeGroup = g);

export const getPadPlane = () => padPlane;
export const setPadPlane = (p: PadPlane) => (padPlane = p);

export const getPreviewTab = () => previewTab;
export const setPreviewTab = (t: PreviewTab) => (previewTab = t);

export const getColorModel = () => colorModel;
export const setColorModel = (m: ColorModel) => (colorModel = m);

export const getAuditOpen = () => auditOpen;
export const setAuditOpen = (v: boolean) => (auditOpen = v);

export const getKeymapOpen = () => keymapOpen;
export const setKeymapOpen = (v: boolean) => (keymapOpen = v);
export const toggleKeymap = () => (keymapOpen = !keymapOpen);

export const getLiveEnabled = () => liveEnabled;
export const setLiveEnabled = (v: boolean) => {
    liveEnabled = v;
    if (!v) livePending = false;
};

export const getLivePending = () => livePending;
export const setLivePending = (v: boolean) => (livePending = v);

export const getLivePreviewUsed = () => livePreviewUsed;
export const setLivePreviewUsed = (v: boolean) => (livePreviewUsed = v);

export const getMcpPulse = () => mcpPulse;
export const pulseMcp = () => (mcpPulse = Date.now());

type ToastEntry = {message: string; action: ToastAction | null; duration: number};
const toastQueue: ToastEntry[] = [];
let toastTimer: ReturnType<typeof setTimeout> | null = null;
let queueDepth = $state(0);

function showCurrentToast(): void {
    const entry = toastQueue[0];
    queueDepth = toastQueue.length;
    if (!entry) {
        toastVisible = false;
        toastMessage = '';
        toastAction = null;
        return;
    }
    toastMessage = entry.message;
    toastAction = entry.action;
    toastVisible = true;
    if (toastTimer) clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
        toastTimer = null;
        toastQueue.shift();
        showCurrentToast();
    }, entry.duration);
}

export function showToast(
    message: string,
    opts: {duration?: number; action?: ToastAction} = {}
): void {
    const entry = {
        message,
        action: opts.action ?? null,
        duration: opts.duration ?? 2600,
    };
    if (toastQueue[0]?.message === message) {
        toastQueue[0] = entry;
        showCurrentToast();
        return;
    }
    toastQueue.push(entry);
    if (toastQueue.length === 1) showCurrentToast();
    else queueDepth = toastQueue.length;
}

export function dismissCurrentToast(): void {
    if (toastTimer) clearTimeout(toastTimer);
    toastTimer = null;
    toastQueue.shift();
    showCurrentToast();
}

export const getToastMessage = () => toastMessage;
export const getToastVisible = () => toastVisible;
export const getToastAction = () => toastAction;
export const getToastQueueDepth = () => queueDepth;

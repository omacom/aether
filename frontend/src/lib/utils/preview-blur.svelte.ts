// Window blur in the preview samples. The app's WebKit view renders without
// compositing, where `backdrop-filter` draws nothing. A see-through window
// paints a blurred copy of the wallpaper instead, lined up with the one behind
// it. The copy is small, so it costs a few milliseconds once per blur size.

export interface BlurredCopy {
    url: string;
    width: number;
    height: number;
}

// The width of the copy. A blur hides what a larger one would add.
const WIDTH = 320;
const MAX_COPIES = 24;

let copies = $state.raw<Record<string, BlurredCopy>>({});
const started = new Set<string>();

// One box blur pass along a line of `count` pixels, `step` bytes apart.
function blurLine(
    from: Uint8ClampedArray,
    to: Uint8ClampedArray,
    start: number,
    step: number,
    count: number,
    radius: number
) {
    for (let channel = 0; channel < 3; channel++) {
        const at = (i: number) =>
            from[start + Math.max(0, Math.min(count - 1, i)) * step + channel];
        let sum = 0;
        for (let i = -radius; i <= radius; i++) sum += at(i);
        for (let i = 0; i < count; i++) {
            to[start + i * step + channel] = sum / (radius * 2 + 1);
            sum += at(i + radius + 1) - at(i - radius);
        }
    }
}

function blur(data: Uint8ClampedArray, w: number, h: number, radius: number) {
    const other = new Uint8ClampedArray(data);
    for (let pass = 0; pass < 2; pass++) {
        for (let y = 0; y < h; y++)
            blurLine(data, other, y * w * 4, 4, w, radius);
        for (let x = 0; x < w; x++)
            blurLine(other, data, x * 4, w * 4, h, radius);
    }
}

function make(key: string, source: string, radius: number) {
    started.add(key);
    const image = new Image();
    image.onload = () => {
        const canvas = document.createElement('canvas');
        canvas.width = WIDTH;
        canvas.height = Math.max(
            1,
            Math.round((WIDTH * image.naturalHeight) / image.naturalWidth)
        );
        const context = canvas.getContext('2d');
        if (!context) return;
        context.drawImage(image, 0, 0, canvas.width, canvas.height);
        const pixels = context.getImageData(0, 0, canvas.width, canvas.height);
        blur(pixels.data, canvas.width, canvas.height, radius);
        context.putImageData(pixels, 0, 0);
        const keys = Object.keys(copies);
        const kept = {...copies};
        if (keys.length >= MAX_COPIES) {
            delete kept[keys[0]];
            started.delete(keys[0]);
        }
        kept[key] = {
            url: canvas.toDataURL('image/jpeg', 0.85),
            width: canvas.width,
            height: canvas.height,
        };
        copies = kept;
    };
    image.src = source;
}

// The copy for a blur of `size` pixels in a sample `sampleWidth` wide, once it
// is ready. Until then the last one of the same wallpaper stands in, so a drag
// does not flash.
let last: {source: string; copy: BlurredCopy} | null = null;

export function blurredCopy(
    source: string,
    size: number,
    sampleWidth: number
): BlurredCopy | undefined {
    const radius = Math.max(
        1,
        Math.round((size * WIDTH) / Math.max(sampleWidth, WIDTH) / 1.5)
    );
    const key = `${radius}|${source}`;
    const copy = copies[key];
    if (copy) {
        last = {source, copy};
        return copy;
    }
    if (!started.has(key)) queueMicrotask(() => make(key, source, radius));
    return last?.source === source ? last.copy : undefined;
}

// The CSS of a see-through window over `copy`. `x` and `y` are where its
// border box sits in the sample.
export function blurredBackground(
    copy: BlurredCopy,
    tint: string,
    sample: {width: number; height: number},
    x: number,
    y: number
) {
    const scale = Math.max(
        sample.width / copy.width,
        sample.height / copy.height
    );
    const width = copy.width * scale;
    const height = copy.height * scale;
    return {
        image: `linear-gradient(${tint}, ${tint}), url("${copy.url}")`,
        size: `auto, ${width}px ${height}px`,
        position: `0 0, ${(sample.width - width) / 2 - x}px ${(sample.height - height) / 2 - y}px`,
    };
}

// Reports the size of a sample inside its border, and each change of it.
export function sampleSize(
    report: (size: {width: number; height: number}) => void
) {
    return (node: HTMLElement) => {
        const read = () =>
            report({width: node.clientWidth, height: node.clientHeight});
        read();
        // jsdom has no layout and no ResizeObserver.
        if (typeof ResizeObserver === 'undefined') return;
        const observer = new ResizeObserver(read);
        observer.observe(node);
        return () => observer.disconnect();
    };
}

declare const __APP_VERSION__: string;

declare module '*.css';

declare module '*.png' {
    const src: string;
    export default src;
}

declare module '*.svg' {
    const src: string;
    export default src;
}

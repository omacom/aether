import '@fontsource-variable/inter';
import '@fontsource-variable/jetbrains-mono';
import './app.css';
import Root from './Root.svelte';
import {mount} from 'svelte';

const app = mount(Root, {
    target: document.getElementById('app')!,
});

export default app;

// main.js — Mimi-Claw entry point
//
// This file is a thin orchestrator. All logic lives in modules:
//   bridge.js       → Wails event bridge
//   pet-runtime.js  → state machine
//   renderers/css.js → CSS theme driver
//   bubble.js       → speech bubble UI

import * as Bridge from './bridge.js';
import * as PetRuntime from './pet-runtime.js';
import * as CSSRenderer from './renderers/css.js';
import * as Bubble from './bubble.js';

async function init() {
    console.log("Initializing Mimi-Claw v2...");

    // 1. Init bubble
    Bubble.init();

    // 2. Load themes and pick default
    const themes = await Bridge.fetchThemes();
    console.log("Themes:", themes);

    if (!themes || themes.length === 0) {
        console.warn("No themes found!");
        return;
    }

    const theme = themes.find(t => t.id === "default_lobster") || themes[0];

    // 3. Init renderer based on theme type
    if (theme.renderer === "css") {
        await CSSRenderer.init(theme);
        PetRuntime.init(CSSRenderer);
    } else {
        console.warn("Unsupported renderer:", theme.renderer);
        return;
    }

    // 4. Connect bridge → runtime
    Bridge.init((event) => {
        PetRuntime.handleEvent(event);
    });

    // 5. Setup UI interactions
    setupUI();

    // 6. Handle window resize scaling
    handleResize();
    window.addEventListener('resize', handleResize);
}

function setupUI() {
    const petContainer = document.getElementById('pet-container');
    const chatInput = document.getElementById('chat-input');
    const chatBtn = document.getElementById('chat-btn');

    // Click pet → excited + bubble
    petContainer.addEventListener('click', () => {
        PetRuntime.setState('excited');
        Bubble.show("嗨嗨！🦞", 2000);
        setTimeout(() => PetRuntime.setState('idle'), 2000);
    });

    // Send message
    const handleSend = () => {
        const text = chatInput.value.trim();
        if (!text) return;

        PetRuntime.setState('thinking');
        Bubble.showThinking();
        Bridge.sendMessage(text);
        chatInput.value = "";
    };

    chatBtn.addEventListener('click', handleSend);
    chatInput.addEventListener('keypress', (e) => {
        if (e.key === 'Enter') handleSend();
    });
}

function handleResize() {
    const scale = window.innerHeight / 400;
    document.getElementById('app').style.zoom = scale;
}

// Boot
if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
} else {
    init();
}

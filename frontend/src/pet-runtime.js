// pet-runtime.js — Pet state machine
//
// States: idle → thinking → speaking → idle
//                                   → excited → idle
//                                   → error   → idle
//
// The runtime receives PetEvents from the bridge and orchestrates
// the renderer + bubble accordingly.

import * as Bubble from './bubble.js';

let renderer = null; // the active renderer module (e.g. renderers/css.js)
let currentState = 'idle';
let returnTimer = null;

/**
 * Initialize the runtime with a renderer module.
 * @param {object} rendererModule - must implement init(themeInfo), setState(name)
 */
export function init(rendererModule) {
    renderer = rendererModule;
}

/**
 * Handle an incoming PetEvent from the bridge.
 * @param {object} event - a typed PetEvent { version, type, requestId, payload }
 */
export function handleEvent(event) {
    const { type, payload } = event;

    if (type === 'pet.state.set') {
        transition(payload.state || 'idle');
        if (payload.message) {
            Bubble.show(payload.message, payload.ttlMs || 5000);
        }
        // Auto-return to idle
        scheduleReturn(payload.ttlMs || 5000);

    } else if (type === 'pet.event') {
        transition('excited');
        if (payload.message) {
            Bubble.show(payload.message, 6000);
        }
        scheduleReturn(6000);
    }
}

/**
 * Programmatically set state (used by UI interactions like clicking the pet).
 */
export function setState(name) {
    transition(name);
}

/**
 * Get the current state name.
 */
export function getState() {
    return currentState;
}

// Internal state transition
function transition(newState) {
    if (returnTimer) {
        clearTimeout(returnTimer);
        returnTimer = null;
    }
    currentState = newState;
    if (renderer) {
        renderer.setState(newState);
    }
}

function scheduleReturn(ms) {
    if (returnTimer) clearTimeout(returnTimer);
    returnTimer = setTimeout(() => {
        transition('idle');
    }, ms);
}

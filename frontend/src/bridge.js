// bridge.js — Wails event bridge
import { EventsOn } from '../wailsjs/runtime/runtime.js';
import { SendMessage, GetThemes } from '../wailsjs/go/backend/App.js';

let eventCallback = null;

/**
 * Initialize the bridge and start listening for backend events.
 * @param {Function} onEvent - callback receiving a PetEvent object
 */
export function init(onEvent) {
    eventCallback = onEvent;

    EventsOn("pet_event", (event) => {
        console.log("[bridge] Received pet_event:", event);
        if (eventCallback) {
            eventCallback(event);
        }
    });
}

/**
 * Send a chat message to the OpenClaw agent via the backend.
 */
export function sendMessage(text) {
    SendMessage(text);
}

/**
 * Fetch available themes from the backend.
 */
export async function fetchThemes() {
    return await GetThemes();
}

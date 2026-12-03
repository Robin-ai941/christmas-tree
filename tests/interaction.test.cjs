const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

// Exercise the page's actual handlers without loading WebGL or camera hardware.
const html = fs.readFileSync(path.join(__dirname, '..', 'index.html'), 'utf8');
function section(from, to) {
    const start = html.indexOf(from);
    const end = html.indexOf(to, start);
    assert.ok(start >= 0 && end > start, 'page section exists');
    return html.slice(start, end);
}

function target() {
    const listeners = new Map();
    const captures = new Set();
    return {
        style: {},
        addEventListener(name, fn) {
            if (!listeners.has(name)) listeners.set(name, []);
            listeners.get(name).push(fn);
        },
        dispatch(name, properties = {}) {
            const event = { pointerId: 1, pointerType: 'mouse', button: 0,
                clientX: 0, clientY: 0, deltaMode: 0, ...properties,
                preventDefault() { this.prevented = true; },
                stopPropagation() { this.stopped = true; } };
            for (const fn of listeners.get(name) || []) fn(event);
            return event;
        },
        setPointerCapture(id) { captures.add(id); },
        hasPointerCapture(id) { return captures.has(id); },
        releasePointerCapture(id) { captures.delete(id); }
    };
}

function controls() {
    const canvas = target();
    const win = Object.assign(target(), { innerWidth: 1000, innerHeight: 800 });
    const state = { mode: 'TREE', photoCount: 3, focusIndex: 0, wheelCooldown: 0,
        zoom: 1, rotation: { x: 0, y: 0 }, dragging: false, manualView: false };
    const context = vm.createContext({ renderer: { domElement: canvas }, window: win,
        STATE: state, performance: { now: () => 1000 },
        setFocusIndex(i) { state.focusIndex = i; } });
    vm.runInContext(section('        function setupViewControls()', '        function setupEvents()'), context);
    context.setupViewControls();
    return { canvas, win, state };
}

test('mouse movement alone does not rotate; left drag rotates in tree and scatter modes', () => {
    for (const mode of ['TREE', 'SCATTER']) {
        const { canvas, state } = controls();
        state.mode = mode;
        canvas.dispatch('pointermove', { clientX: 100 });
        assert.equal(state.rotation.y, 0);
        canvas.dispatch('pointerdown', { clientX: 100, clientY: 100 });
        canvas.dispatch('pointermove', { clientX: 200, clientY: 150 });
        assert.ok(state.rotation.y > 0 && state.rotation.x > 0);
        assert.equal(state.manualView, true);
        assert.equal(state.dragging, true);
        canvas.dispatch('pointerup');
        assert.equal(state.dragging, false);
        assert.equal(canvas.dispatch('click').stopped, true, 'drag must not flip a photo');
    }
});

test('right button and a stationary click do not rotate or suppress normal photo clicks', () => {
    const { canvas, state } = controls();
    canvas.dispatch('pointerdown', { button: 2 });
    canvas.dispatch('pointermove', { clientX: 100 });
    assert.equal(state.rotation.y, 0);
    canvas.dispatch('pointerdown', { clientX: 50, clientY: 50 });
    canvas.dispatch('pointermove', { clientX: 52, clientY: 51 });
    canvas.dispatch('pointerup');
    assert.equal(state.rotation.y, 0);
    assert.equal(canvas.dispatch('click').stopped, undefined);
});

test('wheel zooms both ways with bounds; focused photos retain wheel navigation', () => {
    const { canvas, state } = controls();
    assert.equal(canvas.dispatch('wheel', { deltaY: -100 }).prevented, true);
    assert.ok(state.zoom > 1);
    canvas.dispatch('wheel', { deltaY: 100 });
    assert.ok(Math.abs(state.zoom - 1) < 1e-10);
    canvas.dispatch('wheel', { deltaY: -10000 });
    assert.equal(state.zoom, 2.4);
    canvas.dispatch('wheel', { deltaY: 10000 });
    assert.equal(state.zoom, 0.55);
    state.mode = 'FOCUS';
    canvas.dispatch('wheel', { deltaY: 100 });
    assert.equal(state.focusIndex, 1);
    assert.equal(state.zoom, 0.55);
    canvas.dispatch('wheel', { deltaY: 100 });
    assert.equal(state.focusIndex, 1, 'wheel navigation is debounced');
});

test('single touch rotates; pinch zooms without rotation; cancellation and blur release input', () => {
    const { canvas, win, state } = controls();
    const touch = { pointerType: 'touch', clientX: 100, clientY: 100 };
    canvas.dispatch('pointerdown', touch);
    canvas.dispatch('pointermove', { ...touch, clientX: 150 });
    assert.ok(state.rotation.y > 0);
    const rotation = state.rotation.y;
    canvas.dispatch('pointerdown', { ...touch, pointerId: 2, clientX: 250 });
    canvas.dispatch('pointermove', { ...touch, pointerId: 2, clientX: 350 });
    assert.equal(state.zoom, 2);
    assert.equal(state.rotation.y, rotation);
    canvas.dispatch('pointercancel', { pointerId: 2 });
    assert.equal(state.dragging, true);
    win.dispatch('blur');
    assert.equal(state.dragging, false);
    canvas.dispatch('pointermove', { ...touch, clientX: 500 });
    assert.equal(state.rotation.y, rotation);
});

function deferred() {
    let resolve, reject;
    const promise = new Promise((yes, no) => { resolve = yes; reject = no; });
    return { promise, resolve, reject };
}
const tick = () => new Promise(resolve => setImmediate(resolve));
function stream() {
    const track = { stopped: 0, stop() { this.stopped++; } };
    return { track, getTracks: () => [track] };
}
function model() {
    return { closed: 0, detections: 0, close() { this.closed++; },
        detectForVideo() { this.detections++; return { landmarks: [] }; } };
}
function camera() {
    const video = { srcObject: null, readyState: 2, currentTime: 1 };
    const models = [], streams = [], frames = [];
    const elements = { webcam: video, 'webcam-wrapper': { style: {} },
        'camera-select': { style: {}, appendChild() {} } };
    const mediaDevices = {
        async enumerateDevices() { return [{ kind: 'videoinput', deviceId: 'test' }]; },
        async getUserMedia() { const s = stream(); streams.push(s); return s; }
    };
    const context = vm.createContext({ video, handLandmarker: null, navigator: { mediaDevices },
        document: { getElementById: id => elements[id], createElement: () => ({}) },
        debugInfo: {}, STATE: { hand: { detected: false }, pinch: { wasDown: false } },
        performance: { now: () => 1000 }, console: { warn() {} },
        requestAnimationFrame: fn => frames.push(fn), processGestures() {},
        FilesetResolver: { async forVisionTasks() { return {}; } },
        HandLandmarker: { async createFromOptions() { const m = model(); models.push(m); return m; } }
    });
    vm.runInContext(section('        function stopCamera()', '        // 修复核心：'), context);
    return { context, video, mediaDevices, models, streams, frames };
}

test('close releases stream/model; retry reloads gestures and keeps one prediction loop', async () => {
    const { context: c, video, streams, models, frames } = camera();
    c.startCameraAndGestures();
    await tick();
    assert.equal(c.handLandmarker, models[0]);
    assert.equal(video.srcObject, streams[0]);
    assert.equal(frames.length, 1);
    c.stopCamera();
    assert.equal(models[0].closed, 1);
    assert.equal(streams[0].track.stopped, 1);
    assert.equal(video.srcObject, null);
    assert.equal(c.handLandmarker, null);
    c.startCameraAndGestures();
    await tick();
    assert.equal(c.handLandmarker, models[1]);
    assert.equal(video.srcObject, streams[1]);
    assert.equal(frames.length, 1, 'retry does not start a second animation loop');
    frames.shift()();
    assert.equal(models[1].detections, 1, 'new model processes the video after retry');
    assert.equal(frames.length, 1);
});

test('repeated retry clicks share pending model and camera requests', async () => {
    const { context: c, models, streams } = camera();
    c.startCameraAndGestures();
    c.startCameraAndGestures();
    c.startCameraAndGestures();
    await tick();
    assert.equal(models.length, 1);
    assert.equal(streams.length, 1);
});

test('late camera permission result after close is stopped and cannot replace a restarted stream', async () => {
    const { context: c, video, mediaDevices } = camera();
    const pending = deferred();
    mediaDevices.getUserMedia = () => pending.promise;
    c.startCameraAndGestures();
    await tick();
    c.stopCamera();
    const current = stream();
    mediaDevices.getUserMedia = async () => current;
    c.startCameraAndGestures();
    await tick();
    const stale = stream();
    pending.resolve(stale);
    await tick();
    assert.equal(stale.track.stopped, 1);
    assert.equal(video.srcObject, current);
    assert.equal(current.track.stopped, 0);
});

test('late model result after close is disposed and cannot overwrite a newer model', async () => {
    const { context: c } = camera();
    const pending = deferred();
    c.HandLandmarker.createFromOptions = () => pending.promise;
    c.startCameraAndGestures();
    await tick();
    c.stopCamera();
    const current = model();
    c.HandLandmarker.createFromOptions = async () => current;
    c.startCameraAndGestures();
    await tick();
    const stale = model();
    pending.resolve(stale);
    await tick();
    assert.equal(stale.closed, 1);
    assert.equal(c.handLandmarker, current);
    assert.equal(current.closed, 0);
});

test('WASM load failure is caught and a later retry can load gestures', async () => {
    const { context: c } = camera();
    c.FilesetResolver.forVisionTasks = async () => { throw new Error('WASM unavailable'); };
    c.startCameraAndGestures();
    await tick();
    assert.equal(c.handLandmarker, null);
    c.FilesetResolver.forVisionTasks = async () => ({});
    c.startCameraAndGestures();
    await tick();
    assert.ok(c.handLandmarker);
});

test('permission denial can be retried without duplicate requests', async () => {
    const { context: c, video, mediaDevices } = camera();
    mediaDevices.getUserMedia = async () => { throw new Error('Permission denied'); };
    c.startCameraAndGestures();
    await tick();
    assert.equal(video.srcObject, null);
    const next = stream();
    mediaDevices.getUserMedia = async () => next;
    c.startCameraAndGestures();
    await tick();
    assert.equal(video.srcObject, next);
    assert.ok(c.handLandmarker);
});

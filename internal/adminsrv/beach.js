// The tune of the 404 page, written for it: eight bars of surf guitar over drums, which the sea
// then washes into a slow electronic dream. Everything is made here, with no recording.
'use strict';

function score(ctx, out, t0) {
  const hz = n => 440 * Math.pow(2, (n - 69) / 12);
  const noise = ctx.createBuffer(1, ctx.sampleRate * 2, ctx.sampleRate);
  for (let i = 0, d = noise.getChannelData(0); i < d.length; i++) d[i] = Math.random() * 2 - 1;
  const gain = (v, to) => { const g = ctx.createGain(); g.gain.value = v; g.connect(to); return g; };
  const filter = (type, f, to, q) => { const x = ctx.createBiquadFilter(); x.type = type; x.frequency.value = f; if (q) x.Q.value = q; x.connect(to); return x; };

  const master = ctx.createDynamicsCompressor();
  master.connect(gain(.8, out));
  // a spring-tank sort of room, and an echo for the dream
  const room = ctx.createConvolver(), tail = ctx.createBuffer(2, ctx.sampleRate * 2.4, ctx.sampleRate);
  for (let c = 0; c < 2; c++) for (let i = 0, d = tail.getChannelData(c); i < d.length; i++) d[i] = (Math.random() * 2 - 1) * Math.pow(1 - i / d.length, 3);
  room.buffer = tail; room.connect(gain(.35, master));
  const beat = 60 / 148, echo = ctx.createDelay(2), back = ctx.createGain();
  echo.delayTime.value = beat * .75; back.gain.value = .42; echo.connect(back).connect(echo); echo.connect(gain(.5, master));

  // one voice: oscillator, its own envelope, into the given buses
  const note = (type, n, at, len, level, buses, opts = {}) => {
    const o = ctx.createOscillator(), g = ctx.createGain(), a = opts.attack || .006;
    o.type = type; o.frequency.setValueAtTime(hz(n), at); o.detune.value = opts.detune || 0;
    if (opts.glide) o.frequency.exponentialRampToValueAtTime(hz(n + opts.glide), at + len);
    g.gain.setValueAtTime(0, at); g.gain.linearRampToValueAtTime(level, at + a);
    g.gain.setValueAtTime(level, at + Math.max(a, len - (opts.release || .05)));
    g.gain.linearRampToValueAtTime(0, at + len);
    o.connect(g); for (const b of buses) g.connect(b);
    o.start(at); o.stop(at + len + .02);
  };
  const hit = (at, len, level, to) => {
    const s = ctx.createBufferSource(), g = ctx.createGain();
    s.buffer = noise; g.gain.setValueAtTime(level, at); g.gain.exponentialRampToValueAtTime(.001, at + len);
    s.connect(g).connect(to); s.start(at, Math.random()); s.stop(at + len);
  };

  const surf = ctx.createGain(), dream = ctx.createGain();
  surf.connect(master); surf.connect(room); dream.connect(master); dream.connect(room);
  const guitar = filter('lowpass', 2600, filter('highpass', 180, surf), 2);
  const bass = filter('lowpass', 500, surf), snare = filter('bandpass', 1900, surf, .8), hats = filter('highpass', 7000, surf);

  // [note, length in eighths]; a note of a quarter or more is picked fast, tremolo, as surfers do
  const riff = [
    [69, 1], [72, 1], [76, 2], [74, 1], [72, 1], [74, 2], [71, 1], [72, 1], [69, 4], [64, 2],
    [69, 1], [72, 1], [76, 2], [79, 1], [77, 1], [76, 2], [74, 1], [76, 1], [72, 4], [71, 2],
    [81, 2], [79, 1], [76, 1], [77, 3], [76, 1], [74, 2], [72, 1], [71, 1], [72, 2], [74, 2],
    [76, 1], [74, 1], [72, 1], [71, 1], [68, 2], [71, 2], [69, 8],
  ];
  let at = t0;
  for (const [n, len] of riff) {
    const d = len * beat / 2, picks = len >= 2 ? len * 2 : 1;
    for (let i = 0; i < picks; i++) {
      note('sawtooth', n, at + i * d / picks, d / picks * .9, .16, [guitar], { release: .03 });
      note('square', n - 12, at + i * d / picks, d / picks * .7, .04, [guitar]);
    }
    at += d;
  }
  const roots = [45, 41, 43, 40, 41, 36, 40, 45, 45]; // Am F G E F C E Am
  const surfEnd = t0 + 34 * beat;
  for (let b = 0, t = t0; t < surfEnd; b++, t += beat) {
    const root = roots[Math.min(Math.floor(b / 4), roots.length - 1)];
    note('triangle', root, t, beat * .45, .34, [bass]);
    note('triangle', root + (b % 2 ? 7 : 12), t + beat / 2, beat * .4, .24, [bass]);
    note('sine', 40, t, .16, b % 2 ? 0 : .7, [surf], { glide: -14 });
    if (b % 2) hit(t, .18, .5, snare);
    hit(t, .04, .18, hats); hit(t + beat / 2, .04, .12, hats);
  }
  // the roll into the last chord, and a wave breaking over it
  for (let i = 0; i < 8; i++) hit(surfEnd - (8 - i) * beat / 4, .1, .2 + i * .05, snare);
  const wash = ctx.createBufferSource(), sea = filter('lowpass', 400, ctx.createGain()), swell = ctx.createGain();
  wash.buffer = noise; wash.loop = true; wash.connect(sea); sea.disconnect(); sea.connect(swell); swell.connect(master); swell.connect(room);
  swell.gain.setValueAtTime(0, surfEnd - 3); swell.gain.linearRampToValueAtTime(.22, surfEnd + 1.5); swell.gain.linearRampToValueAtTime(.04, surfEnd + 6); swell.gain.linearRampToValueAtTime(0, surfEnd + 20);
  sea.frequency.setValueAtTime(400, surfEnd - 3); sea.frequency.exponentialRampToValueAtTime(3500, surfEnd + 1.5); sea.frequency.exponentialRampToValueAtTime(300, surfEnd + 9);
  wash.start(surfEnd - 3); wash.stop(surfEnd + 20);

  // the surf goes under as the dream comes up
  const from = surfEnd - 3, chord = 3.6;
  surf.gain.setValueAtTime(1, from); surf.gain.linearRampToValueAtTime(0, surfEnd + 2.5);
  const pad = filter('lowpass', 500, dream);
  pad.frequency.setValueAtTime(500, from); pad.frequency.linearRampToValueAtTime(2200, from + 10); pad.frequency.linearRampToValueAtTime(600, from + 22);
  const chords = [[57, 60, 64, 71], [53, 57, 60, 64], [48, 55, 64, 71], [55, 59, 62, 69], [53, 57, 64, 69], [57, 64, 71, 72]];
  chords.forEach((c, i) => {
    const t = from + i * chord;
    for (const n of c) for (const detune of [-9, 9]) note('sawtooth', n, t, chord + 1.6, .028, [pad], { detune, attack: 1.4, release: 1.8 });
    note('sine', c[0] - 12, t, chord + .4, .2, [dream], { attack: .8, release: 1 });
    for (let k = 0; k < 8; k++) note('sine', c[[0, 2, 1, 3, 2, 3, 1, 2][k]] + 12, t + k * chord / 8, .5, .07 * (i < 5 ? 1 : 1 - k / 8), [dream, echo], { release: .45 });
  });
  const end = from + chords.length * chord + 2;
  dream.gain.setValueAtTime(0, from); dream.gain.linearRampToValueAtTime(1, surfEnd + 2);
  dream.gain.setValueAtTime(1, end - 6); dream.gain.linearRampToValueAtTime(0, end);
  return end - t0 + 1;
}

// played once; a browser that wants a click first gets the button
(() => {
  if (typeof document === 'undefined') return;
  const button = document.getElementById('music');
  const Audio = window.AudioContext || window.webkitAudioContext;
  if (!button || !Audio) return;
  let ctx = null, done = 0;
  const label = () => { button.textContent = ctx ? '■ ' + button.dataset.stop : '♪ ' + button.dataset.play; button.setAttribute('aria-pressed', String(!!ctx)); };
  const stop = () => { clearTimeout(done); if (ctx) ctx.close(); ctx = null; label(); };
  const play = c => { ctx = c; done = setTimeout(stop, score(c, c.destination, c.currentTime + .1) * 1000); label(); };
  button.onclick = () => { if (ctx) return stop(); const c = new Audio(); c.resume(); play(c); };
  button.hidden = false; label();
  const first = new Audio();
  if (first.state === 'running') play(first); else first.close();
})();

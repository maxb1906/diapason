/* Diapason — interface graphique : bilan et tests interactifs. */
(function () {
  "use strict";
  const C = window.Casse, el = C.el, t = C.t;
  const manual = { mic: "", camera: "", speaker: "" };
  let streams = [];

  function stopAll() { streams.forEach((s) => s.getTracks().forEach((tr) => tr.stop())); streams = []; }

  function renderCheck(sec) {
    const out = el("div");
    const go = async () => {
      let r;
      try { r = await C.busy(out, C.call("check", manual)); } catch (_) { return; }
      C.reportView(out, r);
    };
    sec.append(el("div", { class: "cx-panel" }, el("h2", null, t("diapason.report.check")),
      el("button", { class: "cx-btn pri", onclick: go }, t("app.run"))), out);
    go();
  }

  function verdict(id) {
    const status = el("span", { class: "cx-mut" });
    const set = (v) => { manual[id] = v; status.textContent = v === "ok" ? "✔" : "✖"; };
    return el("div", { class: "cx-row" },
      el("button", { class: "cx-btn", onclick: () => set("ok") }, t("diapason.ui.ok")),
      el("button", { class: "cx-btn", onclick: () => set("ko") }, t("diapason.ui.ko")), status);
  }

  function renderTests(sec) {
    const err = el("p", { class: "cx-err" });
    const fail = (e) => { err.textContent = t("diapason.ui.denied", e && e.message ? e.message : e); };
    // Micro : vumètre.
    const bar = el("div", { style: { height: "14px", width: "0%", background: "#2c5d8f", transition: "width .1s" } });
    const mic = async () => {
      try {
        const s = await navigator.mediaDevices.getUserMedia({ audio: true }); streams.push(s);
        const ctx = new AudioContext(), an = ctx.createAnalyser(); ctx.createMediaStreamSource(s).connect(an);
        const buf = new Uint8Array(an.fftSize);
        const tick = () => { if (!s.active) return; an.getByteTimeDomainData(buf); let m = 0; buf.forEach((v) => { m = Math.max(m, Math.abs(v - 128)); }); bar.style.width = Math.min(100, m * 1.2) + "%"; requestAnimationFrame(tick); };
        tick();
      } catch (e) { fail(e); }
    };
    // Caméra : aperçu.
    const video = el("video", { autoplay: true, muted: true, playsinline: true, style: { maxWidth: "360px", background: "#000" } });
    const cam = async () => {
      try { const s = await navigator.mediaDevices.getUserMedia({ video: true }); streams.push(s); video.srcObject = s; } catch (e) { fail(e); }
    };
    // Haut-parleurs : bip à gauche puis à droite.
    const spk = () => {
      const ctx = new AudioContext();
      [-1, 1].forEach((pan, i) => {
        const o = ctx.createOscillator(), p = ctx.createStereoPanner(), g = ctx.createGain();
        o.frequency.value = 440; p.pan.value = pan; g.gain.value = 0.2;
        o.connect(g).connect(p).connect(ctx.destination);
        o.start(ctx.currentTime + i * 1.2); o.stop(ctx.currentTime + i * 1.2 + 0.8);
      });
    };
    sec.append(el("div", { class: "cx-panel" }, el("h2", null, t("diapason.ui.tests")), el("p", { class: "cx-mut" }, t("diapason.ui.tests.help")), err,
      el("h3", null, t("diapason.ui.mic")), el("div", { class: "cx-row" }, el("button", { class: "cx-btn", onclick: mic }, t("diapason.ui.start")),
        el("button", { class: "cx-btn", onclick: stopAll }, t("diapason.ui.stop"))), el("div", { style: { border: "1px solid #ccc", width: "360px" } }, bar), verdict("mic"),
      el("h3", null, t("diapason.ui.camera")), el("div", { class: "cx-row" }, el("button", { class: "cx-btn", onclick: cam }, t("diapason.ui.start")),
        el("button", { class: "cx-btn", onclick: stopAll }, t("diapason.ui.stop"))), video, verdict("camera"),
      el("h3", null, t("diapason.ui.speaker")), el("button", { class: "cx-btn", onclick: spk }, t("diapason.ui.start")), verdict("speaker")));
  }

  function build() {
    stopAll();
    C.tabs(document.getElementById("tabs"), document.getElementById("main"), [
      { id: "check", label: t("diapason.report.check"), render: renderCheck },
      { id: "tests", label: t("diapason.ui.tests"), render: renderTests },
    ]);
  }
  C.init({ letter: "D", onLang: build }).then(build).catch((e) => document.body.append(C.errorBox(e)));
})();

export class Scanner {
  constructor(video, viewport, onMarker) {
    Object.assign(this, { video, viewport, onMarker });
    this.source = document.createElement("canvas");
    this.ctx = this.source.getContext("2d", { willReadFrequently: true });
    this.detector = new AR.Detector();
    this.generation = 0;
  }
  async start() {
    this.stop();
    const generation = this.generation;
    if (!navigator.mediaDevices?.getUserMedia)
      throw Error("Для доступа к камере открой сайт по HTTPS.");
    const stream = await navigator.mediaDevices.getUserMedia({
      audio: false,
      video: { facingMode: { ideal: "environment" }, width: { ideal: 1280 } },
    });
    if (generation !== this.generation) {
      stream.getTracks().forEach((t) => t.stop());
      return;
    }
    this.stream = stream;
    this.video.srcObject = stream;
    await this.video.play();
    if (generation !== this.generation) return;
    this.stream.getVideoTracks()[0].onended = () => {
      this.stop();
      this.onMarker(null);
    };
    const tick = () => {
      if (generation !== this.generation) return;
      if (this.video.readyState >= 2) this.detect();
      this.timer = setTimeout(tick, 90);
    };
    tick();
  }
  detect() {
    const v = this.video,
      area = v.parentElement;
    const ratio = Math.min(1, 640 / Math.max(v.videoWidth, v.videoHeight));
    const w = Math.max(1, Math.round(v.videoWidth * ratio)),
      h = Math.max(1, Math.round(v.videoHeight * ratio));
    const fit = Math.min(area.clientWidth / w, area.clientHeight / h);
    for (const el of [v, this.viewport]) {
      el.style.width = w * fit + "px";
      el.style.height = h * fit + "px";
    }
    if (this.source.width !== w || this.source.height !== h || !this.posit) {
      this.source.width = w;
      this.source.height = h;
      this.focal = Math.max(w, h);
      this.posit = new POS.Posit(2, this.focal);
    }
    this.ctx.drawImage(v, 0, 0, w, h);
    const candidates = this.detector
      .detect(this.ctx.getImageData(0, 0, w, h))
      .filter((m) => this.ids.has(m.id));
    const areaOf = (m) =>
      Math.abs(
        m.corners.reduce((a, p, i) => {
          const n = m.corners[(i + 1) % 4];
          return a + p.x * n.y - p.y * n.x;
        }, 0),
      );
    candidates.sort((a, b) => areaOf(b) - areaOf(a));
    const marker = candidates[0];
    if (!marker) {
      this.onMarker(null);
      return;
    }
    const points = marker.corners.map((p) => ({
      x: p.x - w / 2,
      y: h / 2 - p.y,
    }));
    this.onMarker(marker.id, this.posit.pose(points), w, h, this.focal);
  }
  stop() {
    this.generation++;
    clearTimeout(this.timer);
    this.stream?.getTracks().forEach((t) => {
      t.onended = null;
      t.stop();
    });
    this.stream = null;
    this.video.srcObject = null;
    for (const el of [this.video, this.viewport]) {
      el.style.width = "";
      el.style.height = "";
    }
  }
}

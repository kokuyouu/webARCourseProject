import * as T from "../lib/three/three.module.min.js";
const steel = 0x33473c,
  white = 0xf2ffe7,
  gold = 0xffaf55;
function part(group, geometry, color, x = 0, y = 0, z = 0, lit = false) {
  const material = new T.MeshStandardMaterial({
    color,
    metalness: 0.35,
    roughness: 0.32,
    emissive: lit ? color : 0,
    emissiveIntensity: 0.35,
  });
  const mesh = new T.Mesh(geometry, material);
  mesh.position.set(x, y, z);
  group.add(mesh);
  return mesh;
}
const box = (g, c, x, y, z, w, h, d) =>
  part(g, new T.BoxGeometry(w, h, d), c, x, y, z);
const ring = (g, c, r, t, z, arc = Math.PI * 2) =>
  part(g, new T.TorusGeometry(r, t, 10, 72, arc), c, 0, 0, z, true);
function assembly(id, color, state) {
  const group = new T.Group(),
    dial = new T.Group(),
    lamps = [];
  group.add(dial);
  if (id === "hero" || id === "final") {
    part(dial, new T.IcosahedronGeometry(0.4), color, 0, 0, 0, true);
    for (let i = 0; i < 3; i++) {
      const rotor = ring(
        dial,
        i === 1 ? white : color,
        0.58 + i * 0.14,
        0.018 + i * 0.004,
        0,
        Math.PI * (1.65 + i * 0.09),
      );
      rotor.rotation.set(0.7 + i * 0.65, 0.3 + i * 0.64, i);
    }
    const cage = new T.LineSegments(
      new T.EdgesGeometry(new T.IcosahedronGeometry(0.94)),
      new T.LineBasicMaterial({ color: 0x769277 }),
    );
    dial.add(cage);
  } else {
    const base = box(group, steel, 0, 0, -0.13, 1.65, 1.35, 0.16);
    for (const x of [-0.72, 0.72])
      for (const y of [-0.55, 0.55])
        part(
          base,
          new T.CylinderGeometry(0.035, 0.035, 0.06, 8),
          white,
          x,
          y,
          0.09,
        ).rotation.x = Math.PI / 2;
    if (id === "power") {
      const coil = ring(dial, color, 0.48, 0.085, 0.04, Math.PI * 1.64);
      coil.rotation.z = Math.PI * 0.68;
      box(group, white, 0, 0.59, 0.07, 0.08, 0.17, 0.1);
      part(group, new T.OctahedronGeometry(0.19), color, 0, 0, 0.1, true);
    }
    if (id === "signal" || id === "core") {
      for (let i = 0; i < 3; i++) {
        const geo =
          id === "core"
            ? new T.OctahedronGeometry(0.22)
            : new T.SphereGeometry(0.16, 24, 16);
        lamps.push(part(group, geo, color, (i - 1) * 0.53, 0, 0.16));
        for (let j = 0; j <= i; j++)
          box(
            group,
            white,
            (i - 1) * 0.53 + (j - i / 2) * 0.075,
            -0.34,
            0,
            0.04,
            0.09,
            0.04,
          );
      }
    }
    if (id === "router") {
      for (const [x, y] of [
        [0, 0.56],
        [0.56, 0],
      ])
        box(group, white, x, y, 0.03, 0.19, 0.19, 0.09);
      box(dial, gold, 0, 0.21, 0.08, 0.09, 0.46, 0.05);
      box(dial, gold, 0.21, 0, 0.08, 0.46, 0.09, 0.05);
      part(dial, new T.SphereGeometry(0.1), color, 0, 0, 0.07);
    }
    if (id === "memory") {
      group.remove(dial);
      dial.add(...[...group.children]);
      group.add(dial);
      box(dial, color, 0, 0, 0.03, 0.68, 0.58, 0.16);
      for (let i = 0; i < state.contacts; i++) {
        const x = (i - (state.contacts - 1) / 2) * 0.37;
        box(dial, gold, x, 0, -0.24, 0.17, 0.63, 0.09);
      }
    }
  }
  return { group, dial, lamps };
}
export class Display {
  constructor(host) {
    this.host = host;
    this.renderer = new T.WebGLRenderer({ alpha: true, antialias: true });
    this.renderer.setPixelRatio(Math.min(devicePixelRatio, 2));
    this.camera = new T.PerspectiveCamera(43, 1, 0.03, 200);
    this.scene = new T.Scene();
    this.scene.add(new T.HemisphereLight(0xffffff, 0x728371, 2.4));
    const sun = new T.DirectionalLight(0xffffff, 2.6);
    sun.position.set(-2, 4, 5);
    this.scene.add(sun);
    this.anchor = new T.Group();
    this.scene.add(this.anchor);
    this.move(host);
    this.set("hero", 0xc9fa73, {});
    this.renderer.setAnimationLoop((time) => this.frame(time / 1000));
    this.observer = new ResizeObserver(() => this.resize());
    this.observer.observe(host);
  }
  move(host) {
    this.observer?.disconnect();
    this.host = host;
    host.append(this.renderer.domElement);
    this.observer?.observe(host);
    this.resize();
  }
  resize() {
    const w = this.host.clientWidth,
      h = this.host.clientHeight;
    if (!w || !h) return;
    this.renderer.setSize(w, h);
    this.camera.aspect = w / h;
    if (!this.ar) this.camera.fov = 43;
    this.camera.updateProjectionMatrix();
  }
  set(id, color, state) {
    if (this.model) {
      this.anchor.remove(this.model.group);
      this.model.group.traverse((o) => {
        o.geometry?.dispose();
        o.material?.dispose();
      });
    }
    this.id = id;
    this.state = state;
    this.model = assembly(id, color, state);
    this.anchor.add(this.model.group);
  }
  preview() {
    this.ar = false;
    this.anchor.matrixAutoUpdate = true;
    this.anchor.visible = true;
    this.anchor.position.set(0, 0, -3.05);
    this.anchor.rotation.set(0, 0, 0);
    this.anchor.scale.setScalar(1);
    this.resize();
  }
  pose(p, w, h, f) {
    const r = p.bestRotation,
      t = p.bestTranslation,
      values = [...r.flat(), ...t];
    if (!values.every(Number.isFinite) || t[2] <= 0) {
      this.anchor.visible = false;
      return;
    }
    this.ar = true;
    this.anchor.matrixAutoUpdate = false;
    this.anchor.visible = true;
    this.camera.fov = (2 * Math.atan(h / (2 * f)) * 180) / Math.PI;
    this.camera.aspect = w / h;
    this.camera.updateProjectionMatrix();
    this.anchor.matrix.set(
      r[0][0],
      r[0][1],
      -r[0][2],
      t[0],
      r[1][0],
      r[1][1],
      -r[1][2],
      t[1],
      -r[2][0],
      -r[2][1],
      r[2][2],
      -t[2],
      0,
      0,
      0,
      1,
    );
    this.anchor.matrixWorldNeedsUpdate = true;
  }
  frame(t) {
    const { dial, lamps } = this.model,
      s = this.state;
    if (this.id === "hero" || this.id === "final")
      dial.rotation.set(0.3, t * 0.28, t * 0.09);
    if (this.id === "power" || this.id === "router")
      dial.rotation.z = (-s.angle * Math.PI) / 2;
    if (this.id === "memory")
      dial.rotation.y += (Number(s.flipped) * Math.PI - dial.rotation.y) * 0.14;
    lamps.forEach((lamp, i) => {
      const pulsing = this.id === "core" && i === s.channel;
      const bright =
        this.id === "core"
          ? pulsing
            ? (1 + Math.sin(t * 4)) * 0.9
            : 0.08
          : s.playback === i
            ? 2
            : 0.02;
      lamp.material.emissive.copy(lamp.material.color);
      lamp.material.emissiveIntensity = bright;
      lamp.scale.setScalar(pulsing ? 1 + bright * 0.2 : 1);
    });
    this.renderer.render(this.scene, this.camera);
  }
}

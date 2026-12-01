import assert from "node:assert/strict";
import test from "node:test";
import { act, initial } from "../docs/js/stations.js";

test("all three variants can be solved using the displayed clue", (t) => {
  for (let index = 0; index < 3; index++) {
    const random = t.mock.method(Math, "random", () => (index + 0.5) / 3);
    for (const id of ["power", "router"]) {
      const state = initial(id);
      const confirm = id === "power" ? 2 : 1;
      assert.equal(state.angle, index + 1);
      assert.equal(act(id, confirm, state), "miss");
      for (let step = 0; step < 4 - (index + 1); step++)
        act(id, id === "power" ? 1 : 0, state);
      assert.equal(act(id, confirm, state), "win");
    }
    const memory = initial("memory");
    assert.equal(memory.contacts, index + 2);
    assert.equal(act("memory", index + 1, memory), "miss");
    act("memory", 0, memory);
    const core = initial("core");
    assert.equal(core.channel, index);
    for (let button = 0; button < 3; button++) {
      const expected = button === index ? "win" : "miss";
      assert.equal(act("memory", button + 1, memory), expected);
      assert.equal(act("core", button, core), expected);
    }
    random.mock.restore();
  }
});

test("signal replays the same four flashes after a wrong answer", (t) => {
  const draws = [0.99, 0, 0.99, 0.5];
  t.mock.method(Math, "random", () => draws.shift());
  const state = initial("signal");
  assert.deepEqual(state.sequence, [2, 0, 2, 1]);
  assert.equal(act("signal", 3, state), "wait");
  assert.equal(act("signal", 0, state), "play");
  state.shown = true;
  assert.equal(act("signal", 3, state), "next");
  assert.equal(act("signal", 2, state), "miss");
  assert.deepEqual(state.pulses, []);
  assert.equal(act("signal", 0, state), "play");
  assert.deepEqual([3, 1, 3, 2].map((i) => act("signal", i, state)), [
    "next", "next", "next", "win",
  ]);
});

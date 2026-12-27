import { expect, test } from "vitest";
import { encodeWav } from "./wav";

test("writes a valid 16 bit mono header", () => {
  const v = new DataView(encodeWav(new Float32Array([0, 1, -1])));
  const tag = (at: number) => String.fromCharCode(...[0, 1, 2, 3].map((i) => v.getUint8(at + i)));
  expect([tag(0), tag(8), tag(36)]).toEqual(["RIFF", "WAVE", "data"]);
  expect(v.getUint32(24, true)).toBe(16000);
  expect(v.getUint32(40, true)).toBe(6);
});

test("clips samples that are too loud", () => {
  const v = new DataView(encodeWav(new Float32Array([2, -2])));
  expect([v.getInt16(44, true), v.getInt16(46, true)]).toEqual([32767, -32767]);
});

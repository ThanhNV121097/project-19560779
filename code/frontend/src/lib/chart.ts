/** A smooth curve through points (Catmull-Rom as cubic Béziers): the template's wavy lines. */
export function smoothPath(points: readonly (readonly [number, number])[]): string {
  if (points.length === 0) return "";
  const n = (v: number) => Math.round(v * 100) / 100;
  let d = `M ${n(points[0][0])} ${n(points[0][1])}`;
  for (let i = 0; i < points.length - 1; i += 1) {
    const p0 = points[i - 1] ?? points[i];
    const p1 = points[i];
    const p2 = points[i + 1];
    const p3 = points[i + 2] ?? p2;
    const c1 = [p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6];
    const c2 = [p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6];
    d += ` C ${n(c1[0])} ${n(c1[1])}, ${n(c2[0])} ${n(c2[1])}, ${n(p2[0])} ${n(p2[1])}`;
  }
  return d;
}

/** The top of a chart's scale: the next round number above the largest value. */
export function niceMax(values: readonly number[]): number {
  const max = Math.max(0, ...values);
  if (max <= 4) return 4;
  const step = max <= 20 ? 4 : max <= 60 ? 10 : 25;
  return Math.ceil(max / step) * step;
}

/** Values as points in a 0–100 box, with a little air above and below. */
export function toPoints(values: readonly number[], max: number): [number, number][] {
  const last = Math.max(1, values.length - 1);
  return values.map((v, i) => [(100 * i) / last, 96 - (92 * v) / (max || 1)]);
}

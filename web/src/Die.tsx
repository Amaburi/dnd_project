import { useEffect, useRef } from "react";
// Build a regular icosahedron. Orient the selected facet to the viewer.
type V = [number, number, number];
const phi = (1 + Math.sqrt(5)) / 2;
const vertices: V[] = [];
for (const a of [-1, 1])
  for (const b of [-phi, phi]) vertices.push([0, a, b], [a, b, 0], [b, 0, a]);
const dot = (a: V, b: V) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
const unit = (a: V) => a.map((n) => n / Math.sqrt(dot(a, a))) as V;
const cross = ([a, b, c]: V, [x, y, z]: V): V => [
  b * z - c * y,
  c * x - a * z,
  a * y - b * x,
];
const faces: V[][] = [];
for (const [i, a] of vertices.entries())
  for (const b of vertices.slice(i + 1))
    for (const c of vertices.slice(vertices.indexOf(b) + 1)) {
      if (
        [dot(a, b), dot(a, c), dot(b, c)].every(
          (n) => Math.abs(n - phi) < 0.001,
        )
      )
        faces.push([a, b, c]);
    }
const normal = ([a, b, c]: V[]) => unit(a.map((v, i) => v + b[i] + c[i]) as V);
export function Die({ value }: { value: number }) {
  const ref = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const ctx = ref.current?.getContext("2d");
    if (!ctx) return;
    const target = faces[value - 1],
      z = normal(target),
      x = unit(cross(z, target[0])),
      y = cross(z, x);
    const basis = faces.map((f) =>
      f.map((v) => [dot(x, v), dot(y, v), dot(z, v)] as V),
    );
    let id = 0;
    const start = performance.now();
    const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
    function draw(now: number) {
      if (!ctx) return;
      const t = reduce ? 1 : Math.min(1, Math.max(0, (now - start) / 850)),
        a = 10 * (1 - t) ** 2;
      const rotate = ([i, j, k]: V): V => {
        const u = i * Math.cos(a) - k * Math.sin(a),
          v = i * Math.sin(a) + k * Math.cos(a);
        return [
          u,
          j * Math.cos(a * 0.8) - v * Math.sin(a * 0.8),
          j * Math.sin(a * 0.8) + v * Math.cos(a * 0.8),
        ];
      };
      ctx.clearRect(0, 0, 200, 200);
      basis.forEach((face, index) => {
        const f = face.map(rotate),
          [nx, ny, nz] = normal(f);
        if (nz <= 0) return;
        ctx.beginPath();
        for (const [x, y] of f) ctx.lineTo(100 + x * 50, 100 + y * 50);
        ctx.closePath();
        ctx.fillStyle =
          "hsl(" +
          (value === 1 ? 355 : 164) +
          " 66% " +
          (26 - ny * 13 - nx * 8 + nz * 6) +
          "%)";
        ctx.fill();
        ctx.lineWidth = 2;
        ctx.strokeStyle = "#ebcc87";
        ctx.stroke();
        if (nz > 0.78) {
          ctx.fillStyle = "#fff3c9";
          ctx.font = "bold 34px Georgia";
          ctx.textAlign = "center";
          ctx.fillText(String(index + 1), 100 + nx * 76, 111 + ny * 76);
        }
      });
      if (t < 1) id = requestAnimationFrame(draw);
    }
    draw(start);
    return () => cancelAnimationFrame(id);
  }, [value]);
  return (
    <canvas
      width={200}
      height={200}
      style={{ width: 65, height: 65 }}
      aria-hidden
      ref={ref}
    />
  );
}

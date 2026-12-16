// Ordered by catalogue race. Each square atlas has two four-by-two expression strips.
const sheets = {
  f: [0, 1, 2, -1, 4, 3, 5, 6, 7, 8, 9, 10, 11, 12],
  m: [0, 1, 2, 3, 4, 13, 5, 6, 7, 8, 9, 10, 11, 12],
};
export function portraitCell(race: number, sex: "f" | "m", mood: number) {
  const sheet = sheets[sex][race];
  if (sheet === -1) return null;
  const rowOffset =
    sheet === 3
      ? Number(sex === "f") * 2
      : sheet === 13
        ? 0
        : Number(sex === "m") * 2;
  const rows = sheet === 13 ? 2 : 4;
  return { sheet, rows, row: rowOffset + Math.floor(mood / 4), col: mood % 4 };
}

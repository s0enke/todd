export const add = (a: number, b: number) => {
  if (a < 0) throw new Error('negative');
  return a + b;
};

export const double = (n: number): number => {
  if (typeof n !== 'number') throw new TypeError('not a number');
  return n * 2;
};

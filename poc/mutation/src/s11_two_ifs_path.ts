export const score = (a: boolean, b: boolean) => {
  let r = 0;
  if (a) r += 1;
  if (b) r += 2;
  return r;
};

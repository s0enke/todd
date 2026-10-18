type Light = 'red' | 'green';
export const next = (l: Light): Light => {
  switch (l) {
    case 'red': return 'green';
    case 'green': return 'red';
  }
};

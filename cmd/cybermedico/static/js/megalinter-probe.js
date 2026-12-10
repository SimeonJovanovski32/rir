// INTENTIONAL MegaLinter failures – test PR, do not merge.
export function probe(callback) {
  const unusedValue = 42;
  try {
    callback();
  } catch (e) {}
}

// Object helpers standing in for what Qt's JavaScript engine lacks: object spread and building objects from pairs.

export function fromEntries(pairs) {
  const o = {};
  for (const [k, v] of pairs) o[k] = v;
  return o;
}

export function merge(...parts) {
  return Object.assign({}, ...parts);
}

export function mapValues(obj, f) {
  return fromEntries(Object.entries(obj).map(([k, v]) => [k, f(v)]));
}

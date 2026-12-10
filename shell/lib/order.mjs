// Order of the sidebar's cards: the user's saved order over the default, and the arithmetic of dragging one.

// arrange returns keys in the saved order; keys missing from it go right after their default predecessor.
export function arrange(saved, keys) {
  const out = [];
  for (const k of saved || []) if (keys.includes(k) && !out.includes(k)) out.push(k);
  keys.forEach((k, i) => {
    if (out.includes(k)) return;
    const prev = i > 0 ? out.indexOf(keys[i - 1]) : -1;
    out.splice(prev + 1, 0, k);
  });
  return out;
}

export function move(list, from, to) {
  const out = list.slice();
  const [item] = out.splice(from, 1);
  out.splice(to, 0, item);
  return out;
}

// slot is where the dragged item lands: the number of other items whose middle lies above its middle y.
export function slot(mids, from, y) {
  return mids.filter((m, i) => i !== from && m < y).length;
}

// shift says which way item i makes room while item from is held over slot to: -1 up, 1 down, 0 stays.
export function shift(i, from, to) {
  if (from < to && i > from && i <= to) return -1;
  if (to < from && i >= to && i < from) return 1;
  return 0;
}

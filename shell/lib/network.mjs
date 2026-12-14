// Orders Wi-Fi networks for the network popup without rebuilding it on every signal change.

// pickNetworks returns named networks, connected then saved then strongest, at most max of them.
export function pickNetworks(networks, max) {
  return networks.filter(n => n.name)
    .sort((a, b) => (b.connected - a.connected) || (b.known - a.known) || (b.signalStrength - a.signalStrength))
    .slice(0, max);
}

// sameNetworks compares by identity: a destroyed network reads as null, and a recreated one is a new object.
export function sameNetworks(a, b) {
  return a.length === b.length && a.every((n, i) => n === b[i]);
}

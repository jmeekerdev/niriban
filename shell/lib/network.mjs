// Orders Wi-Fi networks for the network popup without rebuilding it on every signal change.

// pickNetworks returns named networks, connected then saved then strongest, at most max of them.
export function pickNetworks(networks, max) {
  return networks.filter(n => n.name)
    .sort((a, b) => (b.connected - a.connected) || (b.known - a.known) || (b.signalStrength - a.signalStrength))
    .slice(0, max);
}

export function listKey(networks) {
  return networks.map(n => n.name).join("\n");
}

// Where the pointer went when it left a full-screen surface.

const edge = 40; // px: the last motion before crossing to another monitor lands this close to the edge

// leftScreen reports whether the pointer, last seen at p, left the w×h screen for another monitor;
// the bar's edge leads onto the bar, and leaving mid-screen means a surface opened on top.
export function leftScreen(p, w, h, barEdge) {
  return p.x < edge || p.x > w - edge || (barEdge !== "top" && p.y < edge) || (barEdge !== "bottom" && p.y > h - edge);
}

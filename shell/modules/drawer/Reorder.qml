import QtQuick
import qs.services
import "../../lib/order.mjs" as O

// A column of cards the user drags into their own order by the grip on each card's top edge.
Item {
    id: root
    property var cards: ({})      // key -> Component
    property var defaults: []     // keys in their default order
    property var saved: []
    property real gap: Theme.px(12)
    property Flickable flick: null   // the scroll view's flickable, scrolled when a card is held near its edge
    readonly property var order: O.arrange(saved, defaults)
    signal reordered(var order)

    // The drag in progress: the held card's index, the slot it would land in, the room it takes,
    // its middle when picked up, how far it has moved, and the pointer's y in the scroll view.
    property int from: -1
    property int to: -1
    property real held: 0
    property real mid: 0
    property real moved: 0
    property real pointerY: 0
    property real scrollStart: 0
    readonly property real scrolled: flick && from >= 0 ? flick.contentY - scrollStart : 0
    readonly property real lift: moved + scrolled

    implicitHeight: col.height
    onScrolledChanged: if (from >= 0) over()

    function begin(i, cell) {
        held = cell.height;
        mid = cell.y + cell.height / 2;
        moved = 0;
        scrollStart = flick ? flick.contentY : 0;
        pointerY = flick ? flick.height / 2 : 0;   // no scrolling until the pointer reports where it is
        to = i;
        from = i;
    }
    function over() {
        const mids = [];
        for (let i = 0; i < rep.count; i++) mids.push(rep.itemAt(i).y + rep.itemAt(i).height / 2);
        to = O.slot(mids, from, mid + lift);
    }
    function drop() {
        const f = from, t = to;
        from = -1;
        to = -1;
        if (f >= 0 && t !== f) reordered(O.move(order, f, t));
    }

    Timer {
        interval: 16
        repeat: true
        running: root.from >= 0 && root.flick !== null
        onTriggered: {
            const f = root.flick, zone = Theme.px(56), y = root.pointerY;
            const push = y < zone ? y - zone : y > f.height - zone ? y - (f.height - zone) : 0;
            if (push) f.contentY = Math.max(0, Math.min(f.contentHeight - f.height, f.contentY + push / 4));
        }
    }

    Column {
        id: col
        width: parent.width
        Repeater {
            id: rep
            model: root.order
            Item {
                id: cell
                required property string modelData
                required property int index
                readonly property bool shown: load.item ? load.item.visible : false
                readonly property bool dragging: root.from === index
                width: col.width
                height: shown ? load.height + root.gap : 0   // a hidden card takes no room and no gap
                z: dragging ? 2 : 0

                property real offset: dragging ? root.lift : O.shift(index, root.from, root.to) * root.held
                Behavior on offset { enabled: !cell.dragging; NumberAnimation { duration: Theme.fast; easing.type: Easing.OutCubic } }
                transform: Translate { y: cell.offset }

                HoverHandler { id: hover }
                Loader {
                    id: load
                    width: parent.width
                    sourceComponent: root.cards[cell.modelData] ?? null
                    scale: cell.dragging ? 1.02 : 1
                    Behavior on scale { NumberAnimation { duration: Theme.fast } }
                }

                Item {
                    width: Theme.px(56)
                    height: Theme.px(14)
                    anchors.horizontalCenter: parent.horizontalCenter
                    visible: cell.shown
                    opacity: hover.hovered || drag.active ? 1 : 0
                    Behavior on opacity { NumberAnimation { duration: Theme.fast } }
                    Rectangle {
                        anchors.centerIn: parent
                        width: Theme.px(32)
                        height: Theme.px(4)
                        radius: height / 2
                        color: drag.active || grip.hovered ? Theme.accent : Theme.muted
                    }
                    HoverHandler { id: grip; cursorShape: drag.active ? Qt.ClosedHandCursor : Qt.OpenHandCursor }
                    DragHandler {
                        id: drag
                        target: null
                        xAxis.enabled: false
                        onActiveChanged: active ? root.begin(cell.index, cell) : root.drop()
                        onActiveTranslationChanged: if (active) {
                            root.moved = activeTranslation.y;
                            if (root.flick) root.pointerY = root.flick.mapFromItem(null, centroid.scenePosition.x, centroid.scenePosition.y).y;
                            root.over();
                        }
                    }
                }
            }
        }
    }
}

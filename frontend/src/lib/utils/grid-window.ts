// Row math for a windowed card grid. A grid of 10k cards freezes the
// renderer, so a grid mounts only the rows in view plus a buffer. A spacer
// above and a spacer below keep the scroll height of the full list.

export type GridWindowInput = {
    containerWidth: number;
    containerHeight: number;
    scrollTop: number;
    itemCount: number;
    // The minimum card width, in px.
    minCardWidth: number;
    // The gap between cards, in px.
    gap: number;
    // The padding on each side of the scroll container, in px.
    padding: number;
    // The height of the text rows and the palette strip of a card, in px.
    metaRowHeight: number;
    // The border width of a card, in px.
    cardBorder: number;
    // The rows to mount above and below the viewport.
    bufferRows: number;
};

export type GridWindow = {
    columns: number;
    rowHeight: number;
    visibleStart: number;
    visibleEnd: number;
    topSpacer: number;
    bottomSpacer: number;
};

export function computeGridWindow(input: GridWindowInput): GridWindow {
    const {
        containerWidth,
        containerHeight,
        scrollTop,
        itemCount,
        minCardWidth,
        gap,
        padding,
        metaRowHeight,
        cardBorder,
        bufferRows,
    } = input;

    // Available width is the container minus the horizontal padding.
    const innerWidth = Math.max(0, containerWidth - padding * 2);
    const columns = Math.max(
        1,
        Math.floor((innerWidth + gap) / (minCardWidth + gap))
    );
    const cardWidth =
        columns > 0
            ? (innerWidth - (columns - 1) * gap) / columns
            : minCardWidth;
    // One row's pitch: the 16:10 image inside the border, the text rows, the
    // top and bottom border, and the gap below.
    const rowHeight =
        Math.round(((cardWidth - cardBorder * 2) * 10) / 16) +
        metaRowHeight +
        cardBorder * 2 +
        gap;
    const totalRows = Math.ceil(itemCount / columns);
    const firstVisibleRow = Math.max(
        0,
        Math.floor(scrollTop / rowHeight) - bufferRows
    );
    const lastVisibleRow = Math.min(
        totalRows,
        Math.ceil((scrollTop + containerHeight) / rowHeight) + bufferRows
    );
    return {
        columns,
        rowHeight,
        visibleStart: firstVisibleRow * columns,
        visibleEnd: Math.min(itemCount, lastVisibleRow * columns),
        topSpacer: firstVisibleRow * rowHeight,
        bottomSpacer: Math.max(0, (totalRows - lastVisibleRow) * rowHeight),
    };
}

import React from 'react';
import {
  T,
  TLBaseShape,
  TLShapeInfo,
  HTMLContainer,
  ShapeProps,
  RecordType,
  TLOnResizeHandler,
  resizeBox,
  TLResizeInfo,
} from 'tldraw';

// ─── Sticky Note Shape Type ───

type StickyNoteShape = TLBaseShape<
  'sticky-note',
  {
    w: number;
    h: number;
    color: string;
    text: string;
  }
>;

// ─── Color map ───

export const STICKY_NOTE_COLORS: Record<string, string> = {
  yellow: '#FEF3C7',
  pink: '#FCE7F3',
  green: '#D1FAE5',
  blue: '#DBEAFE',
  orange: '#FED7AA',
  purple: '#EDE9FE',
};

export const STICKY_NOTE_TEXT_COLORS: Record<string, string> = {
  yellow: '#92400E',
  pink: '#9D174D',
  green: '#065F46',
  blue: '#1E40AF',
  orange: '#9A3412',
  purple: '#5B21B6',
};

// ─── Shape Definition ───

const stickyNoteShapeType: TLShapeInfo<StickyNoteShape> = {
  id: 'sticky-note',
  props: {
    w: T.number,
    h: T.number,
    color: T.string,
    text: T.string,
  },
  getDefaultProps: () => ({
    w: 200,
    h: 200,
    color: 'yellow',
    text: '',
  }),
};

export { stickyNoteShapeType };
export type { StickyNoteShape };

// ─── Shape Component ───

export function StickyNoteComponent({
  shape,
  isSelected,
  isEditing,
  onShapeChange,
}: {
  shape: StickyNoteShape;
  isSelected: boolean;
  isEditing: boolean;
  onShapeChange?: (shape: StickyNoteShape) => void;
}) {
  const bgColor = STICKY_NOTE_COLORS[shape.props.color] || STICKY_NOTE_COLORS.yellow;
  const textColor = STICKY_NOTE_TEXT_COLORS[shape.props.color] || STICKY_NOTE_TEXT_COLORS.yellow;

  return (
    <HTMLContainer>
      <div
        style={{
          width: shape.props.w,
          height: shape.props.h,
          backgroundColor: bgColor,
          borderRadius: 4,
          border: isSelected ? '2px solid var(--color-primary, #3B82F6)' : '1px solid rgba(0,0,0,0.08)',
          boxShadow: isSelected
            ? '0 4px 16px rgba(0,0,0,0.12)'
            : '0 2px 8px rgba(0,0,0,0.06)',
          padding: 12,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          pointerEvents: isEditing ? 'auto' : 'none',
          position: 'relative',
        }}
      >
        {isEditing ? (
          <textarea
            autoFocus
            value={shape.props.text}
            onChange={(e) => {
              if (onShapeChange) {
                onShapeChange({
                  ...shape,
                  props: { ...shape.props, text: e.target.value },
                });
              }
            }}
            style={{
              width: '100%',
              height: '100%',
              border: 'none',
              background: 'transparent',
              color: textColor,
              fontSize: 14,
              fontFamily: 'inherit',
              resize: 'none',
              outline: 'none',
              lineHeight: 1.5,
            }}
          />
        ) : (
          <div
            style={{
              color: textColor,
              fontSize: 14,
              lineHeight: 1.5,
              wordBreak: 'break-word',
              whiteSpace: 'pre-wrap',
              textAlign: 'center',
              userSelect: 'none',
            }}
          >
            {shape.props.text || 'Double-click to edit'}
          </div>
        )}
      </div>
    </HTMLContainer>
  );
}

// ─── Resize Handler ───

export const onResizeStickyNote: TLOnResizeHandler<StickyNoteShape> = (
  shape,
  info
) => {
  return resizeBox(shape, info);
};

// ─── Sticky Note Tool ───

/**
 * To register the sticky note shape in your tldraw editor, add the following
 * in your editor's onMount callback:
 *
 * editor.defineShape({
 *   id: 'sticky-note' as any,
 *   getDefaultProps: () => ({
 *     w: 200,
 *     h: 200,
 *     color: 'yellow',
 *     text: '',
 *   }),
 *   component: StickyNoteComponent,
 *   onResize: onResizeStickyNote,
 * })
 *
 * Then to create a sticky note from a custom tool button:
 * editor.createShape({
 *   type: 'sticky-note',
 *   x: editor.viewportPageCenter.x - 100,
 *   y: editor.viewportPageCenter.y - 100,
 *   props: { w: 200, h: 200, color: 'yellow', text: '' },
 * })
 */

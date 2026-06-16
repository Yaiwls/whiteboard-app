import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Editor } from 'tldraw';
import {
  ChevronLeft,
  ChevronRight,
  Square,
  Circle,
  Triangle,
  Diamond,
  Hexagon,
  Star,
  ArrowRight,
  Type,
  Minus,
  Image,
  Frame,
  GitBranch,
  Server,
  Monitor,
  Database,
  Cloud,
  Globe,
  Layers,
  Zap,
  MessageSquare,
  StickyNote,
  Clock,
  Flag,
  Heart,
  Lightbulb,
  CheckCircle2,
  XCircle,
  AlertTriangle,
  ThumbsUp,
  ThumbsDown,
  Target,
  Rocket,
  Users,
  Package,
  FileText,
  BarChart3,
  LayoutGrid,
} from 'lucide-react';

// ─── Types ───

interface ShapeDefinition {
  id: string;
  labelKey: string;
  icon: React.ReactNode;
  create: (editor: Editor) => void;
}

interface ShapeCategory {
  id: string;
  labelKey: string;
  icon: React.ReactNode;
  shapes: ShapeDefinition[];
}

// ─── Helpers ───

const STICKY_COLORS: Record<string, { bg: string; text: string }> = {
  yellow: { bg: '#FEF3C7', text: '#92400E' },
  pink: { bg: '#FCE7F3', text: '#9D174D' },
  green: { bg: '#D1FAE5', text: '#065F46' },
  blue: { bg: '#DBEAFE', text: '#1E40AF' },
  orange: { bg: '#FED7AA', text: '#9A3412' },
  purple: { bg: '#EDE9FE', text: '#5B21B6' },
};

function createGeoShape(geo: string, w: number, h: number, text: string = '', fill: string = 'semi', fillColor: string = '#DBEAFE') {
  return (editor: Editor) => {
    const center = editor.viewportPageCenter;
    editor.createShape({
      type: 'geo',
      x: center.x - w / 2,
      y: center.y - h / 2,
      props: { geo, w, h, text, fill, fillColor, color: 'black', dash: 'draw', size: 'm', font: 'sans', textAlign: 'middle', verticalAlign: 'middle', growY: 0, url: '' },
    } as any);
  };
}

function createStickyNote(color: string, text: string = '') {
  return (editor: Editor) => {
    const center = editor.viewportPageCenter;
    const { bg } = STICKY_COLORS[color] || STICKY_COLORS.yellow;
    editor.createShape({
      type: 'geo',
      x: center.x - 100,
      y: center.y - 100,
      props: {
        geo: 'rectangle',
        w: 200,
        h: 200,
        text,
        fill: 'semi',
        fillColor: bg,
        color: 'black',
        dash: 'draw',
        size: 'm',
        font: 'draw',
        textAlign: 'middle',
        verticalAlign: 'middle',
        growY: 0,
        url: '',
      },
    } as any);
  };
}

function createArrowShape(startArrow: string = 'arrow', endArrow: string = 'arrow') {
  return (editor: Editor) => {
    const center = editor.viewportPageCenter;
    editor.createShape({
      type: 'arrow',
      x: center.x - 150,
      y: center.y,
      props: {
        color: 'black',
        fill: 'none',
        dash: 'draw',
        size: 'm',
        arrowheadStart: startArrow,
        arrowheadEnd: endArrow,
        edge: 'straight',
        bend: 0,
        spline: 'line',
        text: '',
        font: 'sans',
        textAlign: 'middle',
      },
    } as any);
  };
}

function createTextShape(text: string = '') {
  return (editor: Editor) => {
    const center = editor.viewportPageCenter;
    editor.createShape({
      type: 'text',
      x: center.x - 100,
      y: center.y - 20,
      props: {
        text: text || 'Text',
        color: 'black',
        size: 'm',
        font: 'sans',
        textAlign: 'middle',
        w: 200,
        autoSize: true,
        growY: 0,
      },
    } as any);
  };
}

function createLineShape() {
  return (editor: Editor) => {
    const center = editor.viewportPageCenter;
    editor.createShape({
      type: 'arrow',
      x: center.x - 150,
      y: center.y,
      props: {
        color: 'black',
        fill: 'none',
        dash: 'draw',
        size: 'm',
        arrowheadStart: 'none',
        arrowheadEnd: 'none',
        edge: 'straight',
        bend: 0,
        spline: 'line',
        text: '',
        font: 'sans',
        textAlign: 'middle',
      },
    } as any);
  };
}

function createFrameShape(name: string = 'Frame') {
  return (editor: Editor) => {
    const center = editor.viewportPageCenter;
    editor.createShape({
      type: 'frame',
      x: center.x - 200,
      y: center.y - 150,
      props: { w: 400, h: 300, name, color: '#9CA3AF' },
    } as any);
  };
}

function createNoteShape(text: string, color: string = '#FEF3C7') {
  return (editor: Editor) => {
    const center = editor.viewportPageCenter;
    editor.createShape({
      type: 'geo',
      x: center.x - 120,
      y: center.y - 60,
      props: {
        geo: 'rectangle',
        w: 240,
        h: 120,
        text,
        fill: 'semi',
        fillColor: color,
        color: 'black',
        dash: 'draw',
        size: 's',
        font: 'sans',
        textAlign: 'left',
        verticalAlign: 'top',
        growY: 1,
        url: '',
      },
    } as any);
  };
}

// ─── Shape Categories ───

function getCategories(t: (key: string) => string): ShapeCategory[] {
  return [
    // ── Basic Shapes ──
    {
      id: 'basic',
      labelKey: 'shapes.basic',
      icon: <Square size={16} />,
      shapes: [
        { id: 'rect', labelKey: 'shapes.rectangle', icon: <Square size={20} />, create: createGeoShape('rectangle', 160, 100, '') },
        { id: 'round-rect', labelKey: 'shapes.rounded_rect', icon: <Square size={20} style={{ borderRadius: 6 }} />, create: createGeoShape('rectangle', 160, 100, '', 'semi', '#F3F4F6') },
        { id: 'ellipse', labelKey: 'shapes.ellipse', icon: <Circle size={20} />, create: createGeoShape('ellipse', 140, 140, '') },
        { id: 'circle', labelKey: 'shapes.circle', icon: <Circle size={20} />, create: createGeoShape('ellipse', 120, 120, '') },
        { id: 'triangle', labelKey: 'shapes.triangle', icon: <Triangle size={20} />, create: createGeoShape('triangle', 140, 120, '') },
        { id: 'diamond', labelKey: 'shapes.diamond', icon: <Diamond size={20} />, create: createGeoShape('diamond', 140, 140, '') },
        { id: 'hexagon', labelKey: 'shapes.hexagon', icon: <Hexagon size={20} />, create: createGeoShape('hexagon', 150, 120, '') },
        { id: 'star', labelKey: 'shapes.star', icon: <Star size={20} />, create: createGeoShape('star', 140, 140, '') },
        { id: 'cloud', labelKey: 'shapes.cloud', icon: <Cloud size={20} />, create: createGeoShape('cloud', 180, 120, '') },
        { id: 'arrow-geo', labelKey: 'shapes.arrow', icon: <ArrowRight size={20} />, create: createGeoShape('arrow', 160, 80, '') },
        { id: 'rhombus', labelKey: 'shapes.rhombus', icon: <Diamond size={20} />, create: createGeoShape('rhombus-2', 120, 160, '') },
      ],
    },
    // ── Flowchart ──
    {
      id: 'flowchart',
      labelKey: 'shapes.flowchart',
      icon: <GitBranch size={16} />,
      shapes: [
        { id: 'fc-process', labelKey: 'shapes.fc_process', icon: <Square size={20} />, create: createGeoShape('rectangle', 160, 80, t('shapes.fc_process_label'), 'semi', '#DBEAFE') },
        { id: 'fc-decision', labelKey: 'shapes.fc_decision', icon: <Diamond size={20} />, create: createGeoShape('diamond', 140, 140, t('shapes.fc_decision_label'), 'semi', '#FEF3C7') },
        { id: 'fc-start', labelKey: 'shapes.fc_start', icon: <Circle size={20} />, create: createGeoShape('ellipse', 120, 60, t('shapes.fc_start_label'), 'semi', '#D1FAE5') },
        { id: 'fc-end', labelKey: 'shapes.fc_end', icon: <Circle size={20} />, create: createGeoShape('ellipse', 120, 60, t('shapes.fc_end_label'), 'semi', '#FEE2E2') },
        { id: 'fc-io', labelKey: 'shapes.fc_io', icon: <Layers size={20} />, create: createGeoShape('rhombus-2', 160, 80, t('shapes.fc_io_label'), 'semi', '#EDE9FE') },
        { id: 'fc-doc', labelKey: 'shapes.fc_document', icon: <FileText size={20} />, create: createGeoShape('rectangle', 160, 100, t('shapes.fc_document_label'), 'semi', '#FED7AA') },
        { id: 'fc-db', labelKey: 'shapes.fc_database', icon: <Database size={20} />, create: createGeoShape('ellipse', 120, 140, t('shapes.fc_database_label'), 'semi', '#DBEAFE') },
        { id: 'fc-prep', labelKey: 'shapes.fc_preparation', icon: <Hexagon size={20} />, create: createGeoShape('hexagon', 160, 80, t('shapes.fc_preparation_label'), 'semi', '#FCE7F3') },
        { id: 'fc-delay', labelKey: 'shapes.fc_delay', icon: <Clock size={20} />, create: createGeoShape('rectangle', 160, 80, t('shapes.fc_delay_label'), 'semi', '#E0E7FF') },
        { id: 'fc-merge', labelKey: 'shapes.fc_merge', icon: <Triangle size={20} style={{ transform: 'rotate(180deg)' }} />, create: createGeoShape('triangle', 120, 100, '', 'semi', '#F3F4F6') },
      ],
    },
    // ── UML ──
    {
      id: 'uml',
      labelKey: 'shapes.uml',
      icon: <LayoutGrid size={16} />,
      shapes: [
        { id: 'uml-class', labelKey: 'shapes.uml_class', icon: <Square size={20} />, create: createGeoShape('rectangle', 200, 160, 'ClassName
───
+ field: Type
───
+ method()', 'semi', '#FFFFFF') },
        { id: 'uml-interface', labelKey: 'shapes.uml_interface', icon: <Square size={20} style={{ borderStyle: 'dashed' }} />, create: createGeoShape('rectangle', 200, 120, '«interface»
InterfaceName
───
+ method()', 'semi', '#F3F4F6') },
        { id: 'uml-abstract', labelKey: 'shapes.uml_abstract', icon: <Square size={20} style={{ fontStyle: 'italic' }} />, create: createGeoShape('rectangle', 200, 140, '«abstract»
AbstractClass
───
+ abstract method()', 'semi', '#FEF3C7') },
        { id: 'uml-enum', labelKey: 'shapes.uml_enum', icon: <Square size={20} />, create: createGeoShape('rectangle', 180, 140, '«enum»
EnumName
───
VALUE_1
VALUE_2', 'semi', '#DBEAFE') },
        { id: 'uml-package', labelKey: 'shapes.uml_package', icon: <Package size={20} />, create: createNoteShape('com.example.package', '#EDE9FE') },
        { id: 'uml-note', labelKey: 'shapes.uml_note', icon: <FileText size={20} />, create: createNoteShape('Note text here...', '#FEF3C7') },
        { id: 'uml-usecase', labelKey: 'shapes.uml_usecase', icon: <Circle size={20} />, create: createGeoShape('ellipse', 160, 80, 'Use Case', 'semi', '#D1FAE5') },
        { id: 'uml-actor', labelKey: 'shapes.uml_actor', icon: <Users size={20} />, create: createGeoShape('ellipse', 60, 60, 'Actor', 'semi', '#F3F4F6') },
      ],
    },
    // ── Network ──
    {
      id: 'network',
      labelKey: 'shapes.network',
      icon: <Globe size={16} />,
      shapes: [
        { id: 'net-server', labelKey: 'shapes.net_server', icon: <Server size={20} />, create: createGeoShape('rectangle', 80, 120, 'Server', 'semi', '#DBEAFE') },
        { id: 'net-client', labelKey: 'shapes.net_client', icon: <Monitor size={20} />, create: createGeoShape('rectangle', 120, 80, 'Client', 'semi', '#D1FAE5') },
        { id: 'net-database', labelKey: 'shapes.net_database', icon: <Database size={20} />, create: createGeoShape('ellipse', 100, 120, 'DB', 'semi', '#FEF3C7') },
        { id: 'net-cloud', labelKey: 'shapes.net_cloud', icon: <Cloud size={20} />, create: createGeoShape('cloud', 180, 100, 'Cloud', 'semi', '#EDE9FE') },
        { id: 'net-firewall', labelKey: 'shapes.net_firewall', icon: <Shield size={20} />, create: createGeoShape('rectangle', 60, 120, 'FW', 'semi', '#FEE2E2') },
        { id: 'net-router', labelKey: 'shapes.net_router', icon: <Zap size={20} />, create: createGeoShape('diamond', 100, 100, 'Router', 'semi', '#FCE7F3') },
        { id: 'net-switch', labelKey: 'shapes.net_switch', icon: <GitBranch size={20} />, create: createGeoShape('rectangle', 100, 50, 'Switch', 'semi', '#FED7AA') },
        { id: 'net-internet', labelKey: 'shapes.net_internet', icon: <Globe size={20} />, create: createGeoShape('cloud', 200, 120, 'Internet', 'semi', '#E0E7FF') },
      ],
    },
    // ── Connectors ──
    {
      id: 'connectors',
      labelKey: 'shapes.connectors',
      icon: <ArrowRight size={16} />,
      shapes: [
        { id: 'arrow-both', labelKey: 'shapes.arrow_both', icon: <ArrowRight size={20} />, create: createArrowShape('arrow', 'arrow') },
        { id: 'arrow-right', labelKey: 'shapes.arrow_right', icon: <ArrowRight size={20} />, create: createArrowShape('none', 'arrow') },
        { id: 'arrow-left', labelKey: 'shapes.arrow_left', icon: <ArrowRight size={20} style={{ transform: 'scaleX(-1)' }} />, create: createArrowShape('arrow', 'none') },
        { id: 'line', labelKey: 'shapes.line', icon: <Minus size={20} />, create: createLineShape() },
        { id: 'connector-text', labelKey: 'shapes.connector_text', icon: <MessageSquare size={20} />, create: createArrowShape('none', 'arrow') },
      ],
    },
    // ── Text & Frames ──
    {
      id: 'text_frames',
      labelKey: 'shapes.text_frames',
      icon: <Type size={16} />,
      shapes: [
        { id: 'text', labelKey: 'shapes.text', icon: <Type size={20} />, create: createTextShape() },
        { id: 'heading', labelKey: 'shapes.heading', icon: <Type size={20} style={{ fontWeight: 'bold' }} />, create: createTextShape('Heading') },
        { id: 'frame', labelKey: 'shapes.frame', icon: <Frame size={20} />, create: createFrameShape() },
        { id: 'image', labelKey: 'shapes.image', icon: <Image size={20} />, create: (editor: Editor) => {
          const center = editor.viewportPageCenter;
          editor.createShape({
            type: 'image',
            x: center.x - 100,
            y: center.y - 75,
            props: { w: 200, h: 150, assetId: '', url: '', crop: null, objectFit: 'cover' },
          } as any);
        }},
      ],
    },
    // ── Sticky Notes ──
    {
      id: 'stickies',
      labelKey: 'shapes.stickies',
      icon: <StickyNote size={16} />,
      shapes: [
        { id: 'sticky-yellow', labelKey: 'shapes.sticky_yellow', icon: <div style={{ width: 20, height: 20, borderRadius: 3, background: '#FEF3C7' }} />, create: createStickyNote('yellow') },
        { id: 'sticky-pink', labelKey: 'shapes.sticky_pink', icon: <div style={{ width: 20, height: 20, borderRadius: 3, background: '#FCE7F3' }} />, create: createStickyNote('pink') },
        { id: 'sticky-green', labelKey: 'shapes.sticky_green', icon: <div style={{ width: 20, height: 20, borderRadius: 3, background: '#D1FAE5' }} />, create: createStickyNote('green') },
        { id: 'sticky-blue', labelKey: 'shapes.sticky_blue', icon: <div style={{ width: 20, height: 20, borderRadius: 3, background: '#DBEAFE' }} />, create: createStickyNote('blue') },
        { id: 'sticky-orange', labelKey: 'shapes.sticky_orange', icon: <div style={{ width: 20, height: 20, borderRadius: 3, background: '#FED7AA' }} />, create: createStickyNote('orange') },
        { id: 'sticky-purple', labelKey: 'shapes.sticky_purple', icon: <div style={{ width: 20, height: 20, borderRadius: 3, background: '#EDE9FE' }} />, create: createStickyNote('purple') },
      ],
    },
    // ── Stickers & Icons ──
    {
      id: 'stickers',
      labelKey: 'shapes.stickers',
      icon: <Heart size={16} />,
      shapes: [
        { id: 'sticker-check', labelKey: 'shapes.sticker_check', icon: <CheckCircle2 size={20} style={{ color: '#10B981' }} />, create: createGeoShape('circle', 80, 80, '✓', 'solid', '#D1FAE5') },
        { id: 'sticker-cross', labelKey: 'shapes.sticker_cross', icon: <XCircle size={20} style={{ color: '#EF4444' }} />, create: createGeoShape('circle', 80, 80, '✗', 'solid', '#FEE2E2') },
        { id: 'sticker-warn', labelKey: 'shapes.sticker_warn', icon: <AlertTriangle size={20} style={{ color: '#F59E0B' }} />, create: createGeoShape('triangle', 90, 80, '!', 'solid', '#FEF3C7') },
        { id: 'sticker-star', labelKey: 'shapes.sticker_star', icon: <Star size={20} style={{ color: '#F59E0B' }} />, create: createGeoShape('star', 80, 80, '★', 'solid', '#FEF3C7') },
        { id: 'sticker-heart', labelKey: 'shapes.sticker_heart', icon: <Heart size={20} style={{ color: '#EF4444' }} />, create: createGeoShape('circle', 80, 80, '♥', 'solid', '#FCE7F3') },
        { id: 'sticker-lightbulb', labelKey: 'shapes.sticker_lightbulb', icon: <Lightbulb size={20} style={{ color: '#F59E0B' }} />, create: createGeoShape('circle', 80, 80, '💡', 'solid', '#FEF3C7') },
        { id: 'sticker-rocket', labelKey: 'shapes.sticker_rocket', icon: <Rocket size={20} style={{ color: '#3B82F6' }} />, create: createGeoShape('circle', 80, 80, '🚀', 'solid', '#DBEAFE') },
        { id: 'sticker-thumbsup', labelKey: 'shapes.sticker_thumbsup', icon: <ThumbsUp size={20} style={{ color: '#10B981' }} />, create: createGeoShape('circle', 80, 80, '👍', 'solid', '#D1FAE5') },
        { id: 'sticker-thumbsdown', labelKey: 'shapes.sticker_thumbsdown', icon: <ThumbsDown size={20} style={{ color: '#EF4444' }} />, create: createGeoShape('circle', 80, 80, '👎', 'solid', '#FEE2E2') },
        { id: 'sticker-target', labelKey: 'shapes.sticker_target', icon: <Target size={20} style={{ color: '#8B5CF6' }} />, create: createGeoShape('circle', 80, 80, '🎯', 'solid', '#EDE9FE') },
        { id: 'sticker-flag', labelKey: 'shapes.sticker_flag', icon: <Flag size={20} style={{ color: '#EF4444' }} />, create: createGeoShape('rectangle', 100, 60, '⚑', 'solid', '#FEE2E2') },
        { id: 'sticker-chart', labelKey: 'shapes.sticker_chart', icon: <BarChart3 size={20} style={{ color: '#3B82F6' }} />, create: createGeoShape('rectangle', 100, 80, '📊', 'solid', '#DBEAFE') },
      ],
    },
  ];
}

// ─── Component ───

interface ShapePaletteProps {
  editor: Editor | null;
  visible: boolean;
  onToggle: () => void;
}

const ShapePalette: React.FC<ShapePaletteProps> = ({ editor, visible, onToggle }) => {
  const { t } = useTranslation();
  const categories = getCategories(t);
  const [activeCategory, setActiveCategory] = useState<string>('basic');
  const [collapsed, setCollapsed] = useState(false);

  const currentCategory = categories.find((c) => c.id === activeCategory) || categories[0];

  const handleShapeClick = (shape: ShapeDefinition) => {
    if (!editor) return;
    shape.create(editor);
  };

  return (
    <>
      {/* Toggle button (always visible) */}
      {!visible && (
        <button
          onClick={onToggle}
          style={{
            position: 'absolute',
            top: 56,
            left: 8,
            zIndex: 110,
            width: 32,
            height: 32,
            borderRadius: 6,
            border: '1px solid var(--color-border, #E5E7EB)',
            background: 'var(--color-surface, #FFF)',
            cursor: 'pointer',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            boxShadow: '0 1px 4px rgba(0,0,0,0.08)',
            color: 'var(--color-text-secondary, #6B7280)',
          }}
          title={t('shapes.open_palette')}
        >
          <ChevronRight size={16} />
        </button>
      )}

      {visible && (
        <div
          style={{
            position: 'absolute',
            top: 48,
            left: 0,
            bottom: 0,
            width: collapsed ? 44 : 260,
            background: 'var(--color-surface, #FFF)',
            borderRight: '1px solid var(--color-border, #E5E7EB)',
            zIndex: 110,
            display: 'flex',
            flexDirection: 'row',
            transition: 'width 0.15s ease',
            boxShadow: '2px 0 8px rgba(0,0,0,0.04)',
          }}
        >
          {/* Category tabs (narrow column) */}
          <div
            style={{
              width: 44,
              flexShrink: 0,
              borderRight: '1px solid var(--color-border, #E5E7EB)',
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              paddingTop: 4,
              gap: 2,
              overflowY: 'auto',
            }}
          >
            {/* Collapse button */}
            <button
              onClick={() => setCollapsed(!collapsed)}
              style={{
                width: 36,
                height: 28,
                borderRadius: 4,
                border: 'none',
                background: 'transparent',
                cursor: 'pointer',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                color: 'var(--color-text-secondary, #6B7280)',
                marginBottom: 4,
              }}
              title={collapsed ? t('shapes.expand') : t('shapes.collapse')}
            >
              {collapsed ? <ChevronRight size={14} /> : <ChevronLeft size={14} />}
            </button>

            {categories.map((cat) => (
              <button
                key={cat.id}
                onClick={() => { setActiveCategory(cat.id); setCollapsed(false); }}
                title={t(cat.labelKey)}
                style={{
                  width: 36,
                  height: 36,
                  borderRadius: 6,
                  border: 'none',
                  background: activeCategory === cat.id ? 'var(--color-primary-light, #DBEAFE)' : 'transparent',
                  cursor: 'pointer',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  color: activeCategory === cat.id ? 'var(--color-primary, #3B82F6)' : 'var(--color-text-secondary, #6B7280)',
                  transition: 'all 0.1s ease',
                }}
              >
                {cat.icon}
              </button>
            ))}

            {/* Close button */}
            <div style={{ marginTop: 'auto', marginBottom: 8 }}>
              <button
                onClick={onToggle}
                style={{
                  width: 36,
                  height: 28,
                  borderRadius: 4,
                  border: 'none',
                  background: 'transparent',
                  cursor: 'pointer',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  color: 'var(--color-text-secondary, #6B7280)',
                }}
                title={t('shapes.close_palette')}
              >
                <ChevronLeft size={14} />
              </button>
            </div>
          </div>

          {/* Shape grid (expandable) */}
          {!collapsed && (
            <div
              style={{
                flex: 1,
                padding: '8px 8px 8px 12px',
                overflowY: 'auto',
                display: 'flex',
                flexDirection: 'column',
                gap: 4,
              }}
            >
              <div style={{ fontSize: 12, fontWeight: 600, color: 'var(--color-text-secondary, #6B7280)', padding: '4px 0 8px' }}>
                {t(currentCategory.labelKey)}
              </div>

              <div
                style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(2, 1fr)',
                  gap: 6,
                }}
              >
                {currentCategory.shapes.map((shape) => (
                  <button
                    key={shape.id}
                    onClick={() => handleShapeClick(shape)}
                    title={t(shape.labelKey)}
                    style={{
                      display: 'flex',
                      flexDirection: 'column',
                      alignItems: 'center',
                      justifyContent: 'center',
                      gap: 4,
                      padding: '8px 4px',
                      borderRadius: 8,
                      border: '1px solid var(--color-border, #E5E7EB)',
                      background: 'var(--color-surface, #FFF)',
                      cursor: 'pointer',
                      transition: 'all 0.1s ease',
                      minHeight: 64,
                    }}
                    onMouseEnter={(e) => {
                      e.currentTarget.style.background = 'var(--color-background, #F9FAFB)';
                      e.currentTarget.style.borderColor = 'var(--color-primary, #3B82F6)';
                    }}
                    onMouseLeave={(e) => {
                      e.currentTarget.style.background = 'var(--color-surface, #FFF)';
                      e.currentTarget.style.borderColor = 'var(--color-border, #E5E7EB)';
                    }}
                  >
                    <span style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--color-text-primary, #111827)' }}>
                      {shape.icon}
                    </span>
                    <span style={{ fontSize: 10, color: 'var(--color-text-secondary, #6B7280)', textAlign: 'center', lineHeight: 1.2, maxWidth: 90, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {t(shape.labelKey)}
                    </span>
                  </button>
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </>
  );
};

export default ShapePalette;

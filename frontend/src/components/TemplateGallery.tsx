import React, { useState, useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { templatesApi, type TemplateDTO } from '@/api/templates';
import { X, FileText, Layout, GitBranch, Kanban, Brain, PenTool, Trash2 } from 'lucide-react';

interface TemplateGalleryProps {
  onSelect: (templateData: string) => void;
  onClose: () => void;
}

const CATEGORY_ICONS: Record<string, React.ReactNode> = {
  general: <FileText size={20} />,
  diagram: <GitBranch size={20} />,
  project: <Kanban size={20} />,
  brainstorm: <Brain size={20} />,
  design: <PenTool size={20} />,
};

const CATEGORY_COLORS: Record<string, string> = {
  general: '#6B7280',
  diagram: '#3B82F6',
  project: '#10B981',
  brainstorm: '#F59E0B',
  design: '#8B5CF6',
};

const CATEGORIES = ['all', 'general', 'diagram', 'project', 'brainstorm', 'design'];

const TemplateGallery: React.FC<TemplateGalleryProps> = ({ onSelect, onClose }) => {
  const { t } = useTranslation();
  const [templates, setTemplates] = useState<TemplateDTO[]>([]);
  const [activeCategory, setActiveCategory] = useState('all');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchTemplates();
  }, [activeCategory]);

  const fetchTemplates = async () => {
    setLoading(true);
    try {
      const category = activeCategory === 'all' ? undefined : activeCategory;
      const { data } = await templatesApi.listTemplates(category);
      setTemplates(data);
    } catch {
      setTemplates([]);
    } finally {
      setLoading(false);
    }
  };

  const handleSelect = (template: TemplateDTO) => {
    onSelect(template.data || '{}');
  };

  const handleBlank = () => {
    onSelect('{}');
  };

  const handleDelete = async (e: React.MouseEvent, templateId: string) => {
    e.stopPropagation();
    try {
      await templatesApi.deleteTemplate(templateId);
      fetchTemplates();
    } catch {
      // Ignore delete errors
    }
  };

  return (
    <div
      style={{
        position: 'fixed',
        top: 0,
        left: 0,
        right: 0,
        bottom: 0,
        background: 'rgba(0, 0, 0, 0.5)',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        zIndex: 1000,
      }}
      onClick={onClose}
    >
      <div
        style={{
          background: 'var(--color-surface, #fff)',
          borderRadius: 12,
          width: '90%',
          maxWidth: 800,
          maxHeight: '80vh',
          display: 'flex',
          flexDirection: 'column',
          boxShadow: '0 25px 50px rgba(0, 0, 0, 0.25)',
        }}
        onClick={(e) => e.stopPropagation()}
      >
        {/* Header */}
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            padding: '20px 24px',
            borderBottom: '1px solid var(--color-border, #E5E7EB)',
          }}
        >
          <h2 style={{ margin: 0, fontSize: 20, fontWeight: 600 }}>
            {t('templates.title')}
          </h2>
          <button
            className="btn btn-secondary btn-sm"
            onClick={onClose}
          >
            <X size={16} />
          </button>
        </div>

        {/* Category tabs */}
        <div
          style={{
            display: 'flex',
            gap: 4,
            padding: '12px 24px',
            borderBottom: '1px solid var(--color-border, #E5E7EB)',
            overflowX: 'auto',
          }}
        >
          {CATEGORIES.map((cat) => (
            <button
              key={cat}
              onClick={() => setActiveCategory(cat)}
              style={{
                padding: '6px 16px',
                borderRadius: 6,
                border: 'none',
                cursor: 'pointer',
                fontSize: 13,
                fontWeight: activeCategory === cat ? 600 : 400,
                background:
                  activeCategory === cat
                    ? 'var(--color-primary, #3B82F6)'
                    : 'var(--color-background, #F9FAFB)',
                color:
                  activeCategory === cat
                    ? '#fff'
                    : 'var(--color-textSecondary, #6B7280)',
                transition: 'all 0.15s ease',
                whiteSpace: 'nowrap',
              }}
            >
              {t(`templates.${cat}`)}
            </button>
          ))}
        </div>

        {/* Template grid */}
        <div
          style={{
            padding: 24,
            overflowY: 'auto',
            flex: 1,
          }}
        >
          {/* Blank canvas option */}
          <div
            onClick={handleBlank}
            style={{
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              justifyContent: 'center',
              border: '2px dashed var(--color-border, #E5E7EB)',
              borderRadius: 8,
              padding: 24,
              marginBottom: 20,
              cursor: 'pointer',
              transition: 'border-color 0.15s ease, background 0.15s ease',
              background: 'transparent',
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.borderColor = 'var(--color-primary, #3B82F6)';
              e.currentTarget.style.background = 'var(--color-primaryLight, #DBEAFE)';
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.borderColor = 'var(--color-border, #E5E7EB)';
              e.currentTarget.style.background = 'transparent';
            }}
          >
            <Layout size={32} style={{ color: 'var(--color-textMuted, #9CA3AF)', marginBottom: 8 }} />
            <span style={{ fontWeight: 600, fontSize: 14 }}>{t('templates.blank')}</span>
            <span style={{ fontSize: 12, color: 'var(--color-textSecondary, #6B7280)', marginTop: 4 }}>
              {t('templates.blank_description')}
            </span>
          </div>

          {loading ? (
            <div style={{ textAlign: 'center', padding: 40, color: 'var(--color-textMuted)' }}>
              {t('common.loading')}
            </div>
          ) : templates.length === 0 ? (
            <div style={{ textAlign: 'center', padding: 40, color: 'var(--color-textMuted)' }}>
              {t('common.noResults')}
            </div>
          ) : (
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fill, minmax(200px, 1fr))',
                gap: 16,
              }}
            >
              {templates.map((template) => (
                <div
                  key={template.id}
                  onClick={() => handleSelect(template)}
                  style={{
                    border: '1px solid var(--color-border, #E5E7EB)',
                    borderRadius: 8,
                    padding: 16,
                    cursor: 'pointer',
                    transition: 'border-color 0.15s ease, box-shadow 0.15s ease',
                    position: 'relative',
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 8,
                  }}
                  onMouseEnter={(e) => {
                    e.currentTarget.style.borderColor = 'var(--color-primary, #3B82F6)';
                    e.currentTarget.style.boxShadow = '0 4px 12px rgba(59, 130, 246, 0.15)';
                  }}
                  onMouseLeave={(e) => {
                    e.currentTarget.style.borderColor = 'var(--color-border, #E5E7EB)';
                    e.currentTarget.style.boxShadow = 'none';
                  }}
                >
                  {/* Icon */}
                  <div
                    style={{
                      width: 40,
                      height: 40,
                      borderRadius: 8,
                      background: `${CATEGORY_COLORS[template.category || 'general']}15`,
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      color: CATEGORY_COLORS[template.category || 'general'],
                    }}
                  >
                    {CATEGORY_ICONS[template.category || 'general'] || <FileText size={20} />}
                  </div>

                  <div style={{ fontWeight: 600, fontSize: 14 }}>{template.name}</div>
                  {template.description && (
                    <div
                      style={{
                        fontSize: 12,
                        color: 'var(--color-textSecondary, #6B7280)',
                        lineHeight: 1.4,
                      }}
                    >
                      {template.description}
                    </div>
                  )}

                  {template.category && (
                    <span
                      style={{
                        fontSize: 11,
                        color: CATEGORY_COLORS[template.category] || '#6B7280',
                        fontWeight: 500,
                        textTransform: 'uppercase',
                      }}
                    >
                      {t(`templates.${template.category}`)}
                    </span>
                  )}

                  {/* Delete button for non-system templates */}
                  {!template.is_system && (
                    <button
                      onClick={(e) => handleDelete(e, template.id)}
                      style={{
                        position: 'absolute',
                        top: 8,
                        right: 8,
                        background: 'transparent',
                        border: 'none',
                        cursor: 'pointer',
                        color: 'var(--color-textMuted, #9CA3AF)',
                        padding: 4,
                        borderRadius: 4,
                        display: 'flex',
                        alignItems: 'center',
                      }}
                      title={t('templates.delete_template')}
                    >
                      <Trash2 size={14} />
                    </button>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default TemplateGallery;

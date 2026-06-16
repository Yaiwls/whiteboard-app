import React from 'react';
import { useTranslation } from 'react-i18next';
import UserAvatar from './UserAvatar';

interface PresenceUser {
  id: string;
  name: string;
  color: string;
}

interface PresenceIndicatorProps {
  users: Map<string, PresenceUser>;
}

const PresenceIndicator: React.FC<PresenceIndicatorProps> = ({ users }) => {
  const { t } = useTranslation();
  const userList = Array.from(users.values());
  const maxVisible = 4;

  if (userList.length === 0) return null;

  const visibleUsers = userList.slice(0, maxVisible);
  const overflowCount = userList.length - maxVisible;

  return (
    <div
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 0,
      }}
      title={t('presence.viewers') + ': ' + userList.map((u) => u.name).join(', ')}
    >
      {visibleUsers.map((user) => (
        <div
          key={user.id}
          style={{
            marginLeft: -6,
            border: '2px solid var(--color-surface)',
            borderRadius: '50%',
            overflow: 'hidden',
            flexShrink: 0,
          }}
        >
          <UserAvatar name={user.name} size={28} userId={user.id} />
        </div>
      ))}
      {overflowCount > 0 && (
        <div
          style={{
            width: 28,
            height: 28,
            borderRadius: '50%',
            backgroundColor: 'var(--color-text-secondary)',
            color: '#FFFFFF',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            fontSize: 11,
            fontWeight: 600,
            marginLeft: -6,
            border: '2px solid var(--color-surface)',
            lineHeight: 1,
            flexShrink: 0,
            userSelect: 'none',
          }}
        >
          +{overflowCount}
        </div>
      )}
    </div>
  );
};

export default PresenceIndicator;

import React from 'react';
import { AVATAR_COLORS } from '@/utils/constants';

interface UserAvatarProps {
  name: string;
  avatarUrl?: string | null;
  size?: number;
  userId?: string;
}

const UserAvatar: React.FC<UserAvatarProps> = ({ name, avatarUrl, size = 32, userId }) => {
  if (avatarUrl) {
    return (
      <img
        src={avatarUrl}
        alt={name}
        title={name}
        style={{
          width: size,
          height: size,
          borderRadius: '50%',
          objectFit: 'cover',
          flexShrink: 0,
        }}
      />
    );
  }

  const initials = name
    .split(' ')
    .map((part) => part[0])
    .filter(Boolean)
    .slice(0, 2)
    .join('')
    .toUpperCase();

  const colorKey = userId || name;
  const colorIndex = (() => {
    let hash = 0;
    for (let i = 0; i < colorKey.length; i++) {
      hash = colorKey.charCodeAt(i) + ((hash << 5) - hash);
    }
    return Math.abs(hash) % AVATAR_COLORS.length;
  })();

  const bgColor = AVATAR_COLORS[colorIndex];

  return (
    <div
      style={{
        width: size,
        height: size,
        borderRadius: '50%',
        backgroundColor: bgColor,
        color: '#FFFFFF',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        fontSize: size * 0.4,
        fontWeight: 600,
        flexShrink: 0,
        lineHeight: 1,
        userSelect: 'none',
      }}
      title={name}
    >
      {initials || '?'}
    </div>
  );
};

export default UserAvatar;

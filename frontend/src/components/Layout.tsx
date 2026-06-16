import React from 'react';
import { Outlet, useLocation } from 'react-router-dom';
import Sidebar from './Sidebar';
import Header from './Header';

const Layout: React.FC = () => {
  const location = useLocation();
  const isBoardPage = location.pathname.startsWith('/board/');

  if (isBoardPage) {
    return (
      <div className="layout">
        <div className="layout-main">
          <div className="layout-content" style={{ padding: 0 }}>
            <Outlet />
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="layout">
      <div className="layout-sidebar">
        <Sidebar />
      </div>
      <div className="layout-main">
        <div className="layout-header">
          <Header />
        </div>
        <div className="layout-content">
          <Outlet />
        </div>
      </div>
    </div>
  );
};

export default Layout;

import React from 'react';
import { Layout, Menu } from 'antd';
import {
  DatabaseOutlined,
  SearchOutlined,
  TagsOutlined,
  AppstoreOutlined,
  ApiOutlined,
  ApartmentOutlined,
} from '@ant-design/icons';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';

const { Header, Sider, Content } = Layout;

const menuItems = [
  { key: '/explore', icon: <DatabaseOutlined />, label: '资产浏览' },
  { key: '/search', icon: <SearchOutlined />, label: '全文搜索' },
  { key: '/tags', icon: <TagsOutlined />, label: '标签管理' },
  { key: '/categories', icon: <AppstoreOutlined />, label: '类目管理' },
  { key: '/lineage', icon: <ApartmentOutlined />, label: '数据血缘' },
  { key: '/connector', icon: <ApiOutlined />, label: 'Connector' },
];

const AppLayout: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();

  const selectedKey = menuItems.find((item) =>
    location.pathname.startsWith(item.key)
  )?.key || '/explore';

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Header
        style={{
          display: 'flex',
          alignItems: 'center',
          background: '#001529',
          padding: '0 24px',
        }}
      >
        <div style={{ color: '#fff', fontSize: 18, fontWeight: 600, marginRight: 32 }}>
          Asset Management Platform
        </div>
      </Header>
      <Layout>
        <Sider width={200} style={{ background: '#fff' }}>
          <Menu
            mode="inline"
            selectedKeys={[selectedKey]}
            items={menuItems}
            onClick={({ key }) => navigate(key)}
            style={{ height: '100%', borderRight: 0 }}
          />
        </Sider>
        <Content style={{ padding: 24, background: '#f5f5f5', minHeight: 280 }}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
};

export default AppLayout;

import { createBrowserRouter, Navigate } from 'react-router-dom';
import AppLayout from './components/Layout';
import Explore from './pages/Explore';
import EntityDetail from './pages/EntityDetail';
import SearchPage from './pages/Search';
import TagManagement from './pages/TagManagement';
import CategoryManagement from './pages/CategoryManagement';
import LineagePage from './pages/Lineage';
import ConnectorPage from './pages/Connector';

const router = createBrowserRouter([
  {
    path: '/',
    element: <AppLayout />,
    children: [
      { index: true, element: <Navigate to="/explore" replace /> },
      { path: 'explore', element: <Explore /> },
      { path: 'entity/:id', element: <EntityDetail /> },
      { path: 'search', element: <SearchPage /> },
      { path: 'tags', element: <TagManagement /> },
      { path: 'categories', element: <CategoryManagement /> },
      { path: 'lineage', element: <LineagePage /> },
      { path: 'connector', element: <ConnectorPage /> },
    ],
  },
]);

export default router;

import React from 'react';
import { Tree, Card, Spin } from 'antd';
import type { DataNode } from 'antd/es/tree';

interface TreeItem {
  id: string;
  name: string;
  display_name?: string;
  fqn_hash: string;
  children?: TreeItem[];
}

interface TreePanelProps {
  title: string;
  data: TreeItem[];
  loading: boolean;
  selectedKey?: string;
  onSelect: (key: string, node: TreeItem) => void;
}

function toTreeData(items: TreeItem[]): DataNode[] {
  return (items || []).map((item) => ({
    key: item.fqn_hash || item.id,
    title: item.display_name || item.name,
    children: item.children ? toTreeData(item.children) : undefined,
    data: item,
  }));
}

const TreePanel: React.FC<TreePanelProps> = ({ title, data, loading, selectedKey, onSelect }) => {
  return (
    <Card title={title} size="small" style={{ height: '100%' }}>
      <Spin spinning={loading}>
        <Tree
          treeData={toTreeData(data)}
          selectedKeys={selectedKey ? [selectedKey] : []}
          defaultExpandAll
          onSelect={(keys, info) => {
            if (keys.length > 0) {
              onSelect(keys[0] as string, (info.node as any).data);
            }
          }}
          style={{ minHeight: 200 }}
        />
      </Spin>
    </Card>
  );
};

export default TreePanel;

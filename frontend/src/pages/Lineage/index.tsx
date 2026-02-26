import React, { useEffect, useState } from 'react';
import { Card, Select, InputNumber, Button, Space, Spin, message } from 'antd';
import { useNavigate } from 'react-router-dom';
import { listEntities, type Entity } from '../../api/entity';
import { getLineage, type LineageGraph as LineageGraphType } from '../../api/lineage';
import LineageGraph from '../../components/LineageGraph';

const LineagePage: React.FC = () => {
  const navigate = useNavigate();
  const [entities, setEntities] = useState<Entity[]>([]);
  const [selectedEntity, setSelectedEntity] = useState<string>('');
  const [depth, setDepth] = useState(3);
  const [lineageData, setLineageData] = useState<LineageGraphType | null>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    listEntities({ type: 'table', page: 1, size: 100 }).then((res: any) => {
      setEntities(res.data?.list || []);
    });
  }, []);

  const handleLoad = async () => {
    if (!selectedEntity) {
      message.warning('请选择一个实体');
      return;
    }
    setLoading(true);
    try {
      const res: any = await getLineage(selectedEntity, depth);
      setLineageData(res.data);
    } finally {
      setLoading(false);
    }
  };

  return (
    <Card title="数据血缘">
      <Space style={{ marginBottom: 16 }}>
        <Select
          value={selectedEntity || undefined}
          onChange={setSelectedEntity}
          placeholder="选择实体"
          style={{ width: 400 }}
          showSearch
          filterOption={(input, option) =>
            (option?.label as string)?.toLowerCase().includes(input.toLowerCase())
          }
          options={entities.map((e) => ({
            label: `${e.display_name || e.name} (${e.fqn})`,
            value: e.id,
          }))}
        />
        <InputNumber
          value={depth}
          onChange={(v) => setDepth(v || 3)}
          min={1}
          max={10}
          addonBefore="深度"
        />
        <Button type="primary" onClick={handleLoad} loading={loading}>
          查看血缘
        </Button>
      </Space>

      {loading && <Spin style={{ display: 'block', margin: '40px auto' }} />}

      {lineageData && !loading && (
        <LineageGraph
          nodes={lineageData.nodes || []}
          edges={lineageData.edges || []}
          currentEntityId={selectedEntity}
          onNodeClick={(entityId) => navigate(`/entity/${entityId}`)}
        />
      )}
    </Card>
  );
};

export default LineagePage;

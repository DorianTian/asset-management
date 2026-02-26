import React, { useEffect, useState } from 'react';
import { Card, Table, Select, Row, Col, Tag, Space } from 'antd';
import { useNavigate } from 'react-router-dom';
import { listEntities, type Entity } from '../../api/entity';
import { listCategories, type Category } from '../../api/category';
import TreePanel from '../../components/TreePanel';

const entityTypeOptions = [
  { label: '全部', value: '' },
  { label: 'Table', value: 'table' },
  { label: 'Database', value: 'database' },
  { label: 'Database Service', value: 'databaseService' },
];

const entityTypeColors: Record<string, string> = {
  table: 'blue',
  database: 'green',
  databaseService: 'purple',
  pipeline: 'orange',
};

const Explore: React.FC = () => {
  const navigate = useNavigate();
  const [entities, setEntities] = useState<Entity[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(1);
  const [entityType, setEntityType] = useState('');
  const [categories, setCategories] = useState<Category[]>([]);
  const [catLoading, setCatLoading] = useState(false);

  const fetchEntities = async (p = page, type = entityType) => {
    setLoading(true);
    try {
      const res: any = await listEntities({ type: type || undefined, page: p, size: 20 });
      setEntities(res.data?.list || []);
      setTotal(res.data?.total || 0);
    } finally {
      setLoading(false);
    }
  };

  const fetchCategories = async () => {
    setCatLoading(true);
    try {
      const res: any = await listCategories('asset');
      setCategories(res.data || []);
    } finally {
      setCatLoading(false);
    }
  };

  useEffect(() => {
    fetchEntities();
    fetchCategories();
  }, []);

  const columns = [
    {
      title: '名称',
      dataIndex: 'name',
      key: 'name',
      render: (text: string, record: Entity) => (
        <a onClick={() => navigate(`/entity/${record.id}`)}>
          {record.display_name || text}
        </a>
      ),
    },
    {
      title: 'FQN',
      dataIndex: 'fqn',
      key: 'fqn',
      ellipsis: true,
    },
    {
      title: '类型',
      dataIndex: 'entity_type',
      key: 'entity_type',
      width: 150,
      render: (type: string) => (
        <Tag color={entityTypeColors[type] || 'default'}>{type}</Tag>
      ),
    },
    {
      title: '负责人',
      dataIndex: 'owner',
      key: 'owner',
      width: 100,
    },
    {
      title: '版本',
      dataIndex: 'version',
      key: 'version',
      width: 80,
      render: (v: number) => `v${v.toFixed(1)}`,
    },
    {
      title: '更新时间',
      dataIndex: 'updated_at',
      key: 'updated_at',
      width: 180,
      render: (t: string) => new Date(t).toLocaleString('zh-CN'),
    },
  ];

  return (
    <Row gutter={16}>
      <Col span={5}>
        <TreePanel
          title="资产类目"
          data={categories}
          loading={catLoading}
          onSelect={() => {
            // Filter by category - for now just show all
          }}
        />
      </Col>
      <Col span={19}>
        <Card
          title="资产列表"
          extra={
            <Space>
              <Select
                value={entityType}
                onChange={(v) => {
                  setEntityType(v);
                  setPage(1);
                  fetchEntities(1, v);
                }}
                options={entityTypeOptions}
                style={{ width: 160 }}
              />
            </Space>
          }
        >
          <Table
            columns={columns}
            dataSource={entities}
            rowKey="id"
            loading={loading}
            pagination={{
              current: page,
              total,
              pageSize: 20,
              onChange: (p) => {
                setPage(p);
                fetchEntities(p);
              },
              showTotal: (t) => `共 ${t} 条`,
            }}
          />
        </Card>
      </Col>
    </Row>
  );
};

export default Explore;

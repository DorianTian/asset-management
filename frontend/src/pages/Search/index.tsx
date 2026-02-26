import React, { useState } from 'react';
import { Card, Input, Table, Tag, Select, Row, Col } from 'antd';
import { SearchOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { search, type SearchResult } from '../../api/search';

const entityTypeOptions = [
  { label: '全部类型', value: '' },
  { label: 'Table', value: 'table' },
  { label: 'Database', value: 'database' },
  { label: 'Database Service', value: 'databaseService' },
];

const entityTypeColors: Record<string, string> = {
  table: 'blue',
  database: 'green',
  databaseService: 'purple',
};

const SearchPage: React.FC = () => {
  const navigate = useNavigate();
  const [query, setQuery] = useState('');
  const [entityType, setEntityType] = useState('');
  const [results, setResults] = useState<SearchResult['hits']>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(1);

  const doSearch = async (q = query, type = entityType, p = page) => {
    setLoading(true);
    try {
      const res: any = await search({
        q: q || undefined,
        type: type || undefined,
        page: p,
        size: 20,
      });
      setResults(res.data?.hits || []);
      setTotal(res.data?.total || 0);
    } finally {
      setLoading(false);
    }
  };

  const columns = [
    {
      title: '名称',
      dataIndex: 'name',
      key: 'name',
      render: (text: string, record: any) => (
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
      title: '描述',
      dataIndex: 'description',
      key: 'description',
      ellipsis: true,
    },
  ];

  return (
    <Card title="全文搜索">
      <Row gutter={16} style={{ marginBottom: 16 }}>
        <Col span={12}>
          <Input.Search
            placeholder="搜索资产名称、描述、列名..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onSearch={() => {
              setPage(1);
              doSearch(query, entityType, 1);
            }}
            enterButton={<><SearchOutlined /> 搜索</>}
            size="large"
          />
        </Col>
        <Col span={4}>
          <Select
            value={entityType}
            onChange={(v) => {
              setEntityType(v);
              setPage(1);
              doSearch(query, v, 1);
            }}
            options={entityTypeOptions}
            style={{ width: '100%' }}
            size="large"
          />
        </Col>
      </Row>

      <Table
        columns={columns}
        dataSource={results}
        rowKey="id"
        loading={loading}
        pagination={{
          current: page,
          total,
          pageSize: 20,
          onChange: (p) => {
            setPage(p);
            doSearch(query, entityType, p);
          },
          showTotal: (t) => `共 ${t} 条`,
        }}
      />
    </Card>
  );
};

export default SearchPage;

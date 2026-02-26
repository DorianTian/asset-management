import React, { useState } from 'react';
import { Card, Button, Table, Tag, message, Descriptions, Result } from 'antd';
import { PlayCircleOutlined, CheckCircleOutlined } from '@ant-design/icons';
import client from '../../api/client';

interface MockResult {
  services: number;
  databases: number;
  tables: number;
  tags: number;
  lineages: number;
}

const connectors = [
  {
    name: 'MySQL Production',
    type: 'MySQL',
    host: 'localhost:3306',
    status: 'available',
    fqn: 'mysql_prod',
  },
  {
    name: 'PostgreSQL Analytics',
    type: 'PostgreSQL',
    host: 'localhost:5432',
    status: 'available',
    fqn: 'pg_analytics',
  },
];

const ConnectorPage: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<MockResult | null>(null);

  const handleRun = async () => {
    setLoading(true);
    try {
      const res: any = await client.post('/connector/run');
      setResult(res.data);
      message.success('Mock 数据导入成功');
    } catch {
      message.error('导入失败');
    } finally {
      setLoading(false);
    }
  };

  const columns = [
    { title: '名称', dataIndex: 'name', key: 'name' },
    { title: '类型', dataIndex: 'type', key: 'type', render: (t: string) => <Tag color="blue">{t}</Tag> },
    { title: '地址', dataIndex: 'host', key: 'host' },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (s: string) => <Tag color="green">{s}</Tag>,
    },
  ];

  return (
    <div>
      <Card
        title="Connector 管理"
        extra={
          <Button
            type="primary"
            icon={<PlayCircleOutlined />}
            onClick={handleRun}
            loading={loading}
          >
            触发 Mock 数据导入
          </Button>
        }
      >
        <Table columns={columns} dataSource={connectors} rowKey="fqn" pagination={false} />
      </Card>

      {result && (
        <Card style={{ marginTop: 16 }}>
          <Result
            status="success"
            title="Mock 数据导入完成"
            icon={<CheckCircleOutlined />}
          />
          <Descriptions column={5} bordered>
            <Descriptions.Item label="Database Services">{result.services}</Descriptions.Item>
            <Descriptions.Item label="Databases">{result.databases}</Descriptions.Item>
            <Descriptions.Item label="Tables">{result.tables}</Descriptions.Item>
            <Descriptions.Item label="Tags">{result.tags}</Descriptions.Item>
            <Descriptions.Item label="Lineage Relations">{result.lineages}</Descriptions.Item>
          </Descriptions>
        </Card>
      )}
    </div>
  );
};

export default ConnectorPage;

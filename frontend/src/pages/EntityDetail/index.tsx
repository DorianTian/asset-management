import React, { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Card, Descriptions, Tabs, Table, Tag, Button, Space, Spin, message, Modal, Select,
} from 'antd';
import { ArrowLeftOutlined, TagOutlined, DeleteOutlined } from '@ant-design/icons';
import { getEntityById, deleteEntity, type Entity, type Column } from '../../api/entity';
import { getTagUsagesByEntity, addTagUsage, removeTagUsage, listTags, type Tag as TagType, type TagUsageWithTag } from '../../api/tag';
import { getLineage, type LineageGraph as LineageGraphType } from '../../api/lineage';
import LineageGraph from '../../components/LineageGraph';

const EntityDetail: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [entity, setEntity] = useState<Entity | null>(null);
  const [loading, setLoading] = useState(true);
  const [tagUsages, setTagUsages] = useState<TagUsageWithTag[]>([]);
  const [lineageData, setLineageData] = useState<LineageGraphType | null>(null);
  const [lineageLoading, setLineageLoading] = useState(false);
  const [allTags, setAllTags] = useState<Array<{ fqnHash: string; fqn: string }>>([]);
  const [selectedTagHash, setSelectedTagHash] = useState<string>('');

  const fetchEntity = async () => {
    if (!id) return;
    setLoading(true);
    try {
      const res: any = await getEntityById(id);
      setEntity(res.data);
    } finally {
      setLoading(false);
    }
  };

  const fetchTagUsages = async () => {
    if (!entity) return;
    try {
      const res: any = await getTagUsagesByEntity(entity.fqn_hash);
      setTagUsages(res.data || []);
    } catch {
      // ES or tag not available
    }
  };

  const fetchLineage = async () => {
    if (!id) return;
    setLineageLoading(true);
    try {
      const res: any = await getLineage(id, 5);
      setLineageData(res.data);
    } finally {
      setLineageLoading(false);
    }
  };

  const fetchAllTags = async () => {
    try {
      const res: any = await listTags();
      const flat = flattenTags(res.data || []);
      setAllTags(flat);
    } catch {}
  };

  function flattenTags(tags: TagType[]): Array<{ fqnHash: string; fqn: string }> {
    const result: Array<{ fqnHash: string; fqn: string }> = [];
    for (const tag of tags) {
      result.push({ fqnHash: tag.fqn_hash, fqn: tag.fqn });
      if (tag.children) result.push(...flattenTags(tag.children));
    }
    return result;
  }

  useEffect(() => {
    fetchEntity();
    fetchAllTags();
  }, [id]);

  useEffect(() => {
    if (entity) {
      fetchTagUsages();
    }
  }, [entity]);

  const handleAddTag = async () => {
    if (!selectedTagHash || !entity) return;
    try {
      await addTagUsage(selectedTagHash, entity.fqn_hash);
      message.success('标签添加成功');
      setSelectedTagHash('');
      fetchTagUsages();
    } catch {}
  };

  const handleRemoveTag = async (tagFqnHash: string) => {
    if (!entity) return;
    try {
      await removeTagUsage(tagFqnHash, entity.fqn_hash);
      message.success('标签移除成功');
      fetchTagUsages();
    } catch {}
  };

  const handleDelete = () => {
    Modal.confirm({
      title: '确认删除',
      content: `确定要删除 ${entity?.display_name || entity?.name} 吗？`,
      onOk: async () => {
        if (!id) return;
        await deleteEntity(id);
        message.success('删除成功');
        navigate('/explore');
      },
    });
  };

  if (loading) return <Spin size="large" style={{ display: 'block', margin: '100px auto' }} />;
  if (!entity) return <div>实体不存在</div>;

  const columns: Column[] = entity.json?.columns || [];

  const schemaColumns = [
    { title: '列名', dataIndex: 'name', key: 'name' },
    { title: '类型', dataIndex: 'type', key: 'type' },
    { title: '描述', dataIndex: 'description', key: 'description' },
    {
      title: '可空',
      dataIndex: 'nullable',
      key: 'nullable',
      render: (v: boolean) => (v === false ? '否' : '是'),
    },
  ];

  const tabItems = [
    {
      key: 'schema',
      label: 'Schema',
      children: (
        <Table
          columns={schemaColumns}
          dataSource={columns}
          rowKey="name"
          pagination={false}
          size="small"
        />
      ),
    },
    {
      key: 'tags',
      label: '标签',
      children: (
        <div>
          <Space style={{ marginBottom: 16 }}>
            <Select
              value={selectedTagHash || undefined}
              onChange={setSelectedTagHash}
              placeholder="选择标签"
              style={{ width: 300 }}
              options={allTags.map((t) => ({ label: t.fqn, value: t.fqnHash }))}
              showSearch
              filterOption={(input, option) =>
                (option?.label as string)?.toLowerCase().includes(input.toLowerCase())
              }
            />
            <Button type="primary" onClick={handleAddTag} disabled={!selectedTagHash}>
              添加标签
            </Button>
          </Space>
          <div>
            {tagUsages.map((tu) => (
              <Tag
                key={tu.usage.id}
                closable
                onClose={() => handleRemoveTag(tu.usage.tag_fqn_hash)}
                color="blue"
                style={{ marginBottom: 8, padding: '4px 8px' }}
              >
                <TagOutlined style={{ marginRight: 4 }} />
                {tu.tag.fqn} ({tu.usage.label_type})
              </Tag>
            ))}
            {tagUsages.length === 0 && <span style={{ color: '#999' }}>暂无标签</span>}
          </div>
        </div>
      ),
    },
    {
      key: 'lineage',
      label: '血缘',
      children: (
        <div>
          <Button onClick={fetchLineage} loading={lineageLoading} style={{ marginBottom: 16 }}>
            加载血缘图
          </Button>
          {lineageData && (
            <LineageGraph
              nodes={lineageData.nodes || []}
              edges={lineageData.edges || []}
              currentEntityId={id}
              onNodeClick={(entityId) => navigate(`/entity/${entityId}`)}
            />
          )}
        </div>
      ),
    },
    {
      key: 'version',
      label: '版本',
      children: (
        <Descriptions column={2}>
          <Descriptions.Item label="当前版本">v{entity.version.toFixed(1)}</Descriptions.Item>
          <Descriptions.Item label="创建时间">
            {new Date(entity.created_at).toLocaleString('zh-CN')}
          </Descriptions.Item>
          <Descriptions.Item label="更新时间">
            {new Date(entity.updated_at).toLocaleString('zh-CN')}
          </Descriptions.Item>
        </Descriptions>
      ),
    },
  ];

  return (
    <div>
      <Space style={{ marginBottom: 16 }}>
        <Button icon={<ArrowLeftOutlined />} onClick={() => navigate(-1)}>
          返回
        </Button>
        <Button danger icon={<DeleteOutlined />} onClick={handleDelete}>
          删除
        </Button>
      </Space>

      <Card style={{ marginBottom: 16 }}>
        <Descriptions title={entity.display_name || entity.name} column={3}>
          <Descriptions.Item label="FQN">{entity.fqn}</Descriptions.Item>
          <Descriptions.Item label="类型">
            <Tag color="blue">{entity.entity_type}</Tag>
          </Descriptions.Item>
          <Descriptions.Item label="负责人">{entity.owner || '-'}</Descriptions.Item>
          <Descriptions.Item label="描述" span={3}>
            {entity.description || '-'}
          </Descriptions.Item>
        </Descriptions>
      </Card>

      <Card>
        <Tabs items={tabItems} />
      </Card>
    </div>
  );
};

export default EntityDetail;

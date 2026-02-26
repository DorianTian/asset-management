import React, { useEffect, useState } from 'react';
import { Card, Tree, Button, Modal, Form, Input, Space, message, Popconfirm, Descriptions } from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons';
import { listTags, createTag, updateTag, deleteTag, type Tag } from '../../api/tag';
import type { DataNode } from 'antd/es/tree';

const TagManagement: React.FC = () => {
  const [tags, setTags] = useState<Tag[]>([]);
  const [_loading, setLoading] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingTag, setEditingTag] = useState<Tag | null>(null);
  const [parentTag, setParentTag] = useState<Tag | null>(null);
  const [selectedTag, setSelectedTag] = useState<Tag | null>(null);
  const [form] = Form.useForm();

  const fetchTags = async () => {
    setLoading(true);
    try {
      const res: any = await listTags();
      setTags(res.data || []);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchTags();
  }, []);

  function toTreeData(items: Tag[]): DataNode[] {
    return (items || []).map((item) => ({
      key: item.id,
      title: (
        <span>
          {item.name}
          <span style={{ color: '#999', marginLeft: 8, fontSize: 12 }}>{item.fqn}</span>
        </span>
      ),
      children: item.children ? toTreeData(item.children) : undefined,
      data: item,
    }));
  }

  function findTagById(tags: Tag[], id: string): Tag | null {
    for (const t of tags) {
      if (t.id === id) return t;
      if (t.children) {
        const found = findTagById(t.children, id);
        if (found) return found;
      }
    }
    return null;
  }

  const handleCreate = (parent?: Tag) => {
    setEditingTag(null);
    setParentTag(parent || null);
    form.resetFields();
    if (parent) {
      form.setFieldsValue({ parentFqn: parent.fqn });
    }
    setModalOpen(true);
  };

  const handleEdit = (tag: Tag) => {
    setEditingTag(tag);
    setParentTag(null);
    form.setFieldsValue({ name: tag.name, description: tag.description });
    setModalOpen(true);
  };

  const handleDelete = async (id: string) => {
    await deleteTag(id);
    message.success('删除成功');
    setSelectedTag(null);
    fetchTags();
  };

  const handleSubmit = async () => {
    const values = await form.validateFields();
    if (editingTag) {
      await updateTag(editingTag.id, { name: values.name, description: values.description });
      message.success('更新成功');
    } else {
      const fqn = parentTag ? `${parentTag.fqn}.${values.name}` : values.name;
      const data: any = { fqn, name: values.name, description: values.description };
      if (parentTag) {
        data.parent_fqn_hash = parentTag.fqn_hash;
      }
      await createTag(data);
      message.success('创建成功');
    }
    setModalOpen(false);
    fetchTags();
  };

  return (
    <Card
      title="标签管理"
      extra={
        <Button type="primary" icon={<PlusOutlined />} onClick={() => handleCreate()}>
          新建根标签
        </Button>
      }
    >
      <div style={{ display: 'flex', gap: 16 }}>
        <div style={{ flex: 1 }}>
          <Tree
            treeData={toTreeData(tags)}
            defaultExpandAll
            selectedKeys={selectedTag ? [selectedTag.id] : []}
            onSelect={(keys) => {
              if (keys.length > 0) {
                const tag = findTagById(tags, keys[0] as string);
                setSelectedTag(tag);
              }
            }}
          />
        </div>
        <div style={{ flex: 1 }}>
          {selectedTag ? (
            <Card
              title={selectedTag.name}
              extra={
                <Space>
                  <Button icon={<PlusOutlined />} onClick={() => handleCreate(selectedTag)}>
                    添加子标签
                  </Button>
                  <Button icon={<EditOutlined />} onClick={() => handleEdit(selectedTag)}>
                    编辑
                  </Button>
                  <Popconfirm title="确定删除？会级联删除子标签" onConfirm={() => handleDelete(selectedTag.id)}>
                    <Button danger icon={<DeleteOutlined />}>删除</Button>
                  </Popconfirm>
                </Space>
              }
            >
              <Descriptions column={1}>
                <Descriptions.Item label="FQN">{selectedTag.fqn}</Descriptions.Item>
                <Descriptions.Item label="FQN Hash">{selectedTag.fqn_hash}</Descriptions.Item>
                <Descriptions.Item label="描述">{selectedTag.description || '-'}</Descriptions.Item>
                <Descriptions.Item label="版本">v{selectedTag.version?.toFixed(1)}</Descriptions.Item>
              </Descriptions>
            </Card>
          ) : (
            <div style={{ color: '#999', textAlign: 'center', paddingTop: 60 }}>
              请在左侧选择一个标签查看详情
            </div>
          )}
        </div>
      </div>

      <Modal
        title={editingTag ? '编辑标签' : '新建标签'}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
      >
        <Form form={form} layout="vertical">
          {parentTag && (
            <Form.Item label="父标签">
              <Input disabled value={parentTag.fqn} />
            </Form.Item>
          )}
          <Form.Item name="name" label="标签名称" rules={[{ required: true }]}>
            <Input placeholder="标签名称" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea placeholder="标签描述" />
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
};

export default TagManagement;

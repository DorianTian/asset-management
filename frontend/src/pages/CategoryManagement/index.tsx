import React, { useEffect, useState } from 'react';
import { Card, Tree, Button, Modal, Form, Input, Select, Space, message, Descriptions, Alert } from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, ExclamationCircleOutlined } from '@ant-design/icons';
import {
  listCategories, createCategory, updateCategory, deleteCategory,
  getCategoryDeleteImpact, type Category,
} from '../../api/category';
import type { DataNode } from 'antd/es/tree';

const CategoryManagement: React.FC = () => {
  const [categories, setCategories] = useState<Category[]>([]);
  const [_loading, setLoading] = useState(false);
  const [categoryType, setCategoryType] = useState<string>('asset');
  const [modalOpen, setModalOpen] = useState(false);
  const [editingCat, setEditingCat] = useState<Category | null>(null);
  const [parentCat, setParentCat] = useState<Category | null>(null);
  const [selectedCat, setSelectedCat] = useState<Category | null>(null);
  const [form] = Form.useForm();

  const fetchCategories = async (type = categoryType) => {
    setLoading(true);
    try {
      const res: any = await listCategories(type);
      setCategories(res.data || []);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchCategories();
  }, [categoryType]);

  function toTreeData(items: Category[]): DataNode[] {
    return (items || []).map((item) => ({
      key: item.id,
      title: item.display_name || item.name,
      children: item.children ? toTreeData(item.children) : undefined,
      data: item,
    }));
  }

  function findById(cats: Category[], id: string): Category | null {
    for (const c of cats) {
      if (c.id === id) return c;
      if (c.children) {
        const found = findById(c.children, id);
        if (found) return found;
      }
    }
    return null;
  }

  const handleCreate = (parent?: Category) => {
    setEditingCat(null);
    setParentCat(parent || null);
    form.resetFields();
    form.setFieldsValue({ category_type: categoryType });
    setModalOpen(true);
  };

  const handleEdit = (cat: Category) => {
    setEditingCat(cat);
    setParentCat(null);
    form.setFieldsValue({ name: cat.name, display_name: cat.display_name, description: cat.description });
    setModalOpen(true);
  };

  const handleDelete = async (id: string) => {
    try {
      const impactRes: any = await getCategoryDeleteImpact(id);
      const impact = impactRes.data;

      Modal.confirm({
        title: '确认删除',
        icon: <ExclamationCircleOutlined />,
        content: (
          <div>
            <p>将删除类目 <strong>{impact.category?.name}</strong> 及其子树：</p>
            <ul>
              <li>子类目数量：{impact.sub_categories}</li>
              <li>受影响资产数：{impact.affected_assets}</li>
            </ul>
            <Alert type="warning" message="删除后资产与该类目的绑定关系将被移除" />
          </div>
        ),
        onOk: async () => {
          await deleteCategory(id);
          message.success('删除成功');
          setSelectedCat(null);
          fetchCategories();
        },
      });
    } catch {
      message.error('获取影响范围失败');
    }
  };

  const handleSubmit = async () => {
    const values = await form.validateFields();
    if (editingCat) {
      await updateCategory(editingCat.id, values);
      message.success('更新成功');
    } else {
      const fqn = parentCat ? `${parentCat.fqn}.${values.name}` : `${categoryType}.${values.name}`;
      const data: any = {
        fqn,
        name: values.name,
        display_name: values.display_name,
        description: values.description,
        category_type: categoryType,
      };
      if (parentCat) {
        data.parent_fqn_hash = parentCat.fqn_hash;
      }
      await createCategory(data);
      message.success('创建成功');
    }
    setModalOpen(false);
    fetchCategories();
  };

  return (
    <Card
      title="类目管理"
      extra={
        <Space>
          <Select
            value={categoryType}
            onChange={(v) => {
              setCategoryType(v);
              setSelectedCat(null);
            }}
            options={[
              { label: '资产类目', value: 'asset' },
              { label: '业务类目', value: 'business' },
            ]}
            style={{ width: 120 }}
          />
          <Button type="primary" icon={<PlusOutlined />} onClick={() => handleCreate()}>
            新建根类目
          </Button>
        </Space>
      }
    >
      <div style={{ display: 'flex', gap: 16 }}>
        <div style={{ flex: 1 }}>
          <Tree
            treeData={toTreeData(categories)}
            defaultExpandAll
            selectedKeys={selectedCat ? [selectedCat.id] : []}
            onSelect={(keys) => {
              if (keys.length > 0) {
                setSelectedCat(findById(categories, keys[0] as string));
              }
            }}
          />
        </div>
        <div style={{ flex: 1 }}>
          {selectedCat ? (
            <Card
              title={selectedCat.display_name || selectedCat.name}
              extra={
                <Space>
                  <Button icon={<PlusOutlined />} onClick={() => handleCreate(selectedCat)}>
                    添加子类目
                  </Button>
                  <Button icon={<EditOutlined />} onClick={() => handleEdit(selectedCat)}>
                    编辑
                  </Button>
                  <Button danger icon={<DeleteOutlined />} onClick={() => handleDelete(selectedCat.id)}>
                    删除
                  </Button>
                </Space>
              }
            >
              <Descriptions column={1}>
                <Descriptions.Item label="FQN">{selectedCat.fqn}</Descriptions.Item>
                <Descriptions.Item label="类型">{selectedCat.category_type}</Descriptions.Item>
                <Descriptions.Item label="描述">{selectedCat.description || '-'}</Descriptions.Item>
                <Descriptions.Item label="版本">v{selectedCat.version?.toFixed(1)}</Descriptions.Item>
              </Descriptions>
            </Card>
          ) : (
            <div style={{ color: '#999', textAlign: 'center', paddingTop: 60 }}>
              请在左侧选择一个类目查看详情
            </div>
          )}
        </div>
      </div>

      <Modal
        title={editingCat ? '编辑类目' : '新建类目'}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
      >
        <Form form={form} layout="vertical">
          {parentCat && (
            <Form.Item label="父类目">
              <Input disabled value={parentCat.fqn} />
            </Form.Item>
          )}
          <Form.Item name="name" label="类目名称" rules={[{ required: true }]}>
            <Input placeholder="类目名称" />
          </Form.Item>
          <Form.Item name="display_name" label="显示名称">
            <Input placeholder="显示名称（可选）" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea placeholder="类目描述" />
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
};

export default CategoryManagement;

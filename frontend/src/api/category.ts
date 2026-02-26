import client from './client';

export interface Category {
  id: string;
  category_type: string;
  fqn: string;
  fqn_hash: string;
  name: string;
  display_name?: string;
  description?: string;
  parent_fqn_hash?: string;
  children?: Category[];
  version: number;
}

export function createCategory(data: Partial<Category>) {
  return client.post('/categories', data);
}

export function listCategories(type: string = 'asset') {
  return client.get('/categories', { params: { type } });
}

export function updateCategory(id: string, data: Partial<Category>) {
  return client.put(`/categories/${id}`, data);
}

export function deleteCategory(id: string) {
  return client.delete(`/categories/${id}`);
}

export function addCategoryUsage(category_fqn_hash: string, entity_fqn_hash: string) {
  return client.post('/categories/usage', { category_fqn_hash, entity_fqn_hash });
}

export function removeCategoryUsage(category_fqn_hash: string, entity_fqn_hash: string) {
  return client.delete('/categories/usage', { data: { category_fqn_hash, entity_fqn_hash } });
}

export function getCategoryDeleteImpact(id: string) {
  return client.get(`/categories/${id}/impact`);
}

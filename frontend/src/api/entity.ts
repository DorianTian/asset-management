import client, { type PageResult } from './client';

export interface Entity {
  id: string;
  fqn: string;
  fqn_hash: string;
  entity_type: string;
  name: string;
  display_name?: string;
  description?: string;
  json?: Record<string, any>;
  owner?: string;
  version: number;
  created_at: string;
  updated_at: string;
}

export interface Column {
  name: string;
  type: string;
  description?: string;
  nullable?: boolean;
}

export function createEntity(data: Partial<Entity>) {
  return client.post('/entities', data);
}

export function getEntityById(id: string) {
  return client.get(`/entities/${id}`);
}

export function getEntityByFQN(fqn: string) {
  return client.get(`/entities/name/${fqn}`);
}

export function updateEntity(id: string, data: Partial<Entity>) {
  return client.put(`/entities/${id}`, data);
}

export function deleteEntity(id: string) {
  return client.delete(`/entities/${id}`);
}

export function listEntities(params: { type?: string; page?: number; size?: number }) {
  return client.get<any, { data: PageResult<Entity> }>('/entities', { params });
}

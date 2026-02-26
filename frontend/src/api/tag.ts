import client from './client';

export interface Tag {
  id: string;
  fqn: string;
  fqn_hash: string;
  name: string;
  display_name?: string;
  description?: string;
  parent_fqn_hash?: string;
  children?: Tag[];
  version: number;
}

export interface TagUsageWithTag {
  usage: {
    id: string;
    tag_fqn_hash: string;
    entity_fqn_hash: string;
    label_type: string;
    state: string;
    source?: string;
  };
  tag: Tag;
}

export function createTag(data: Partial<Tag>) {
  return client.post('/tags', data);
}

export function listTags() {
  return client.get('/tags');
}

export function updateTag(id: string, data: Partial<Tag>) {
  return client.put(`/tags/${id}`, data);
}

export function deleteTag(id: string) {
  return client.delete(`/tags/${id}`);
}

export function addTagUsage(tag_fqn_hash: string, entity_fqn_hash: string) {
  return client.post('/tags/usage', { tag_fqn_hash, entity_fqn_hash });
}

export function removeTagUsage(tag_fqn_hash: string, entity_fqn_hash: string) {
  return client.delete('/tags/usage', { data: { tag_fqn_hash, entity_fqn_hash } });
}

export function getTagUsagesByEntity(entityFqnHash: string) {
  return client.get(`/tags/usage/${entityFqnHash}`);
}

import client from './client';

export interface SearchResult {
  total: number;
  hits: Array<{
    id: string;
    fqn: string;
    entity_type: string;
    name: string;
    display_name?: string;
    description?: string;
    owner?: string;
    tags?: string[];
  }>;
}

export function search(params: { q?: string; type?: string; tags?: string; page?: number; size?: number }) {
  return client.get('/search', { params });
}

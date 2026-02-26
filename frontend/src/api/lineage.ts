import client from './client';

export interface LineageNode {
  id: string;
  name: string;
  fqn: string;
  entity_type: string;
  display_name?: string;
}

export interface LineageEdge {
  from_id: string;
  to_id: string;
}

export interface LineageGraph {
  nodes: LineageNode[];
  edges: LineageEdge[];
}

export function getLineage(entityId: string, depth: number = 3) {
  return client.get(`/lineage/${entityId}`, { params: { depth } });
}

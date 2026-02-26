import React, { useCallback, useEffect } from 'react';
import {
  ReactFlow,
  useNodesState,
  useEdgesState,
  MarkerType,
  Position,
  type Node,
  type Edge,
  Background,
  Controls,
  MiniMap,
} from '@xyflow/react';
import '@xyflow/react/dist/style.css';
import dagre from 'dagre';
import type { LineageNode, LineageEdge } from '../../api/lineage';

interface LineageGraphProps {
  nodes: LineageNode[];
  edges: LineageEdge[];
  currentEntityId?: string;
  onNodeClick?: (entityId: string) => void;
}

const nodeWidth = 200;
const nodeHeight = 60;

function getLayoutedElements(
  nodes: Node[],
  edges: Edge[]
): { nodes: Node[]; edges: Edge[] } {
  const g = new dagre.graphlib.Graph();
  g.setDefaultEdgeLabel(() => ({}));
  g.setGraph({ rankdir: 'LR', nodesep: 60, ranksep: 120 });

  nodes.forEach((node) => {
    g.setNode(node.id, { width: nodeWidth, height: nodeHeight });
  });

  edges.forEach((edge) => {
    g.setEdge(edge.source, edge.target);
  });

  dagre.layout(g);

  const layoutedNodes = nodes.map((node) => {
    const pos = g.node(node.id);
    return {
      ...node,
      position: { x: pos.x - nodeWidth / 2, y: pos.y - nodeHeight / 2 },
      sourcePosition: Position.Right,
      targetPosition: Position.Left,
    };
  });

  return { nodes: layoutedNodes, edges };
}

const LineageGraph: React.FC<LineageGraphProps> = ({
  nodes: inputNodes,
  edges: inputEdges,
  currentEntityId,
  onNodeClick,
}) => {
  const [nodes, setNodes, onNodesChange] = useNodesState<Node>([]);
  const [edges, setEdges, onEdgesChange] = useEdgesState<Edge>([]);

  useEffect(() => {
    if (!inputNodes?.length) return;

    const flowNodes: Node[] = inputNodes.map((n) => ({
      id: n.id,
      data: {
        label: (
          <div style={{ textAlign: 'center' }}>
            <div style={{ fontWeight: n.id === currentEntityId ? 700 : 400, fontSize: 13 }}>
              {n.display_name || n.name}
            </div>
            <div style={{ fontSize: 11, color: '#999' }}>{n.entity_type}</div>
          </div>
        ),
      },
      position: { x: 0, y: 0 },
      style: {
        width: nodeWidth,
        height: nodeHeight,
        border: n.id === currentEntityId ? '2px solid #1890ff' : '1px solid #d9d9d9',
        borderRadius: 8,
        background: n.id === currentEntityId ? '#e6f4ff' : '#fff',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
      },
    }));

    const flowEdges: Edge[] = (inputEdges || []).map((e, i) => ({
      id: `e-${i}`,
      source: e.from_id,
      target: e.to_id,
      animated: true,
      markerEnd: { type: MarkerType.ArrowClosed },
      style: { stroke: '#1890ff' },
    }));

    const { nodes: layouted, edges: layoutedEdges } = getLayoutedElements(flowNodes, flowEdges);
    setNodes(layouted);
    setEdges(layoutedEdges);
  }, [inputNodes, inputEdges, currentEntityId]);

  const handleNodeClick = useCallback(
    (_: any, node: Node) => {
      onNodeClick?.(node.id);
    },
    [onNodeClick]
  );

  return (
    <div style={{ width: '100%', height: 500 }}>
      <ReactFlow
        nodes={nodes}
        edges={edges}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onNodeClick={handleNodeClick}
        fitView
        attributionPosition="bottom-left"
      >
        <Background />
        <Controls />
        <MiniMap />
      </ReactFlow>
    </div>
  );
};

export default LineageGraph;

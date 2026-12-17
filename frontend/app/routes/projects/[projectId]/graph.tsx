import { useEffect, useRef, useState } from 'react';
import projectTabs from './project_tabs';
import CytoscapeComponent from 'react-cytoscapejs';
import cytoscape, { type Core, type NodeSingular } from 'cytoscape';
import edgehandles from 'cytoscape-edgehandles';
import { Maximize2, Minimize2, Plus, X } from 'lucide-react';
import { useParams, useNavigate } from 'react-router';
import Scaffold from '~/components/scaffold';
import Tabs from '~/components/tabs';
import { GraphActionCreateEdge, GraphActionCreateNode, GraphActionDeleteNode, GraphActionDeleteEdge, GraphActionUpdateNodePosition, GraphController, useGraphContext } from '~/state/graph.context';

if (!cytoscape('core', 'edgehandles')) cytoscape.use(edgehandles);

const handles = [
    { id: 'in-1', direction: 'input', x: -50, y: -12, label: '1' },
    { id: 'in-2', direction: 'input', x: -50, y: 12, label: '2' },
    { id: 'out-1', direction: 'output', x: 50, y: -12, label: '1' },
    { id: 'out-2', direction: 'output', x: 50, y: 12, label: '2' },
] as const;

const handleId = (nodeId: string, handle: string) => `handle:${nodeId}:${handle}`;

type GraphSelection = { kind: 'node' | 'edge'; id: string };

function Detail({ label, value }: { label: string; value: string | number }) {
    return (
        <div className='border-b border-[var(--color-border)] py-3 last:border-b-0'>
            <dt className='text-xs font-semibold uppercase text-[var(--color-muted)]'>{label}</dt>
            <dd className='mt-1 break-all text-sm text-[var(--color-text)]'>{value}</dd>
        </div>
    );
}

const stylesheet: cytoscape.StylesheetJsonBlock[] = [
    {
        selector: 'node.graph-node',
        style: {
            label: 'data(label)', shape: 'round-rectangle', 'background-color': '#2563eb',
            color: '#ffffff', width: 100, height: 50, 'font-size': 12,
            'text-valign': 'center', 'text-halign': 'center',
        },
    },
    { selector: 'node.graph-node:selected', style: { 'border-width': 3, 'border-color': '#f59e0b' } },
    {
        selector: 'node.graph-handle',
        style: {
            label: 'data(label)', width: 16, height: 16, 'background-color': '#ffffff',
            'border-color': '#1d4ed8', 'border-width': 2, color: '#1d4ed8',
            'font-size': 8, 'font-weight': 'bold', 'text-valign': 'center',
            'text-halign': 'center', 'z-index': 10,
        },
    },
    { selector: 'node.output-handle', style: { 'background-color': '#0f766e', 'border-color': '#ffffff', color: '#ffffff' } },
    { selector: 'node.input-handle.eh-hover', style: { 'background-color': '#b6f0d7' } },
    { selector: 'edge', style: { width: 2, 'line-color': '#64748b', 'target-arrow-color': '#64748b', 'target-arrow-shape': 'triangle', 'curve-style': 'bezier' } },
    { selector: 'edge:selected', style: { width: 4, 'line-color': '#d97706', 'target-arrow-color': '#d97706' } },
    { selector: 'edge.eh-ghost-edge, edge.eh-preview', style: { 'line-color': '#0f766e', 'line-style': 'dashed', 'target-arrow-color': '#0f766e' } },
];

export function Graph({ }: {}) {
    const [graphState, emitGraphAction] = useGraphContext()
    const [selection, setSelection] = useState<GraphSelection | null>(null);
    const [isExpanded, setIsExpanded] = useState(false);
    const cyRef = useRef<Core | null>(null);
    const emitRef = useRef(emitGraphAction);
    emitRef.current = emitGraphAction;
    const selectedNode = selection?.kind === 'node' ? graphState.nodes[selection.id] : undefined;
    const selectedEdge = selection?.kind === 'edge' ? graphState.edges[selection.id] : undefined;

    useEffect(() => {
        if (!isExpanded) return;
        const previousOverflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        const handleEscape = (event: KeyboardEvent) => {
            if (event.key === 'Escape') setIsExpanded(false);
        };
        document.addEventListener('keydown', handleEscape);
        return () => {
            document.body.style.overflow = previousOverflow;
            document.removeEventListener('keydown', handleEscape);
        };
    }, [isExpanded]);

    return (
        <div className={isExpanded ? 'graph-window-expanded fixed inset-0 z-[100] flex h-dvh w-full flex-col gap-3 overflow-hidden bg-(--color-surface-solid) p-3' : 'flex w-full flex-col gap-3'}>
            <div className={`flex w-full min-w-0 flex-col gap-3 lg:flex-row lg:items-stretch ${isExpanded ? 'min-h-0 flex-1' : ''}`}>
                <div className={`flex w-full min-w-0 flex-col lg:flex-1 ${isExpanded ? 'min-h-0 flex-1' : ''}`}>
                    <div role='toolbar' aria-label='Graph tools' className='flex h-12 shrink-0 items-center justify-between gap-3 border border-b-0 border-(--color-border) bg-(--color-surface-solid) px-3'>
                        <button
                            type='button'
                            className='h-8 gap-1.5 rounded border border-transparent bg-(--color-accent) px-3 py-0 text-xs font-semibold text-white shadow-none hover:bg-(--color-accent-hover)'
                            onClick={() => emitGraphAction(new GraphActionCreateNode({
                                positionX: 100,
                                positionY: 100,
                                type: "default"
                            }))}
                        >
                            <Plus size={16} aria-hidden='true' />
                            Add node
                        </button>
                        <button
                            type='button'
                            aria-label={isExpanded ? 'Restore graph size' : 'Expand graph'}
                            aria-pressed={isExpanded}
                            title={isExpanded ? 'Restore graph size' : 'Expand graph'}
                            className='h-8 w-8 shrink-0 rounded border border-transparent bg-transparent p-0 text-(--color-muted) shadow-none hover:bg-(--color-border) hover:text-(--color-text)'
                            onClick={() => setIsExpanded(expanded => !expanded)}
                        >
                            {isExpanded ? <Minimize2 size={16} aria-hidden='true' /> : <Maximize2 size={16} aria-hidden='true' />}
                        </button>
                    </div>
                    <CytoscapeComponent
                        elements={[
                            ...Object.values(graphState.nodes).map(node => ({ data: { id: node.id, label: node.type, data: node }, classes: 'graph-node', position: { x: node.positionX, y: node.positionY } })),
                            ...Object.values(graphState.nodes).flatMap(node => handles.map(handle => ({
                                data: { id: handleId(node.id, handle.id), ownerId: node.id, handleId: handle.id, label: handle.label },
                                classes: `graph-handle ${handle.direction}-handle`,
                                position: { x: node.positionX + handle.x, y: node.positionY + handle.y },
                                grabbable: false, 
                                selectable: false,
                            } as cytoscape.ElementDefinition))),
                            ...Object.values(graphState.edges).map(edge => ({
                                classes: 'graph-edge',
                                data: {
                                    id: edge.id,
                                    source: handleId(edge.source, handles.some(handle => handle.id === edge.sourceHandle) ? edge.sourceHandle : 'out-1'),
                                    target: handleId(edge.target, handles.some(handle => handle.id === edge.targetHandle) ? edge.targetHandle : 'in-1'),
                                    data: edge,
                                },
                            }))
                        ]}
                        stylesheet={stylesheet}
                        cy={cy => {
                            if (cyRef.current === cy) return;
                            cyRef.current = cy;
                            cy.on('select', 'node.graph-node, edge.graph-edge', event => {
                                setSelection({ kind: event.target.isNode() ? 'node' : 'edge', id: event.target.id() });
                            });
                            cy.on('unselect remove', 'node.graph-node, edge.graph-edge', event => {
                                setSelection(current => {
                                    const kind = event.target.isNode() ? 'node' : 'edge';
                                    if (!current || current.kind !== kind || current.id !== event.target.id()) return current;
                                    const selected = cy.$('node.graph-node:selected, edge.graph-edge:selected').filter(element => !element.removed()).last();
                                    return selected.nonempty() ? { kind: selected.isNode() ? 'node' : 'edge', id: selected.id() } : null;
                                });
                            });
                            const connector = cy.edgehandles({
                                snap: false,
                                hoverDelay: 0,
                                canConnect: (source, target) => source.hasClass('output-handle') && target.hasClass('input-handle') && source.data('ownerId') !== target.data('ownerId'),
                            });
                            cy.on('tapstart', 'node.output-handle', event => connector.start(event.target));
                            cy.on('ehcomplete', (_event, source: NodeSingular, target: NodeSingular, edge: cytoscape.CollectionReturnValue) => {
                                edge.remove();
                                emitRef.current(new GraphActionCreateEdge({
                                    source: source.data('ownerId'), sourceHandle: source.data('handleId'),
                                    target: target.data('ownerId'), targetHandle: target.data('handleId'),
                                }));
                            });
                            cy.on('position', 'node.graph-node', event => {
                                const node = event.target;
                                const position = node.position();
                                for (const handle of handles) {
                                    cy.getElementById(handleId(node.id(), handle.id)).position({ x: position.x + handle.x, y: position.y + handle.y });
                                }
                            });
                            cy.on('dragfree', 'node.graph-node', event => {
                                const node = event.target;
                                const position = node.position();
                                emitRef.current(new GraphActionUpdateNodePosition(node.id(), position.x, position.y));
                            });
                        }}
                        className={isExpanded ? 'h-full min-h-0 w-full min-w-0 flex-1 border border-[var(--color-border)] bg-[var(--color-surface-solid)]' : 'w-full min-w-0 h-[min(60vh,40rem)] min-h-[20rem] border border-[var(--color-border)] bg-[var(--color-surface-solid)]'}
                    />
                </div>
                {(selectedNode || selectedEdge) && (
                    <aside aria-label={selectedNode ? 'Node details' : 'Link details'} className={`w-full min-w-0 shrink-0 overflow-auto border flex flex-col border-[var(--color-border)] bg-[var(--color-surface-solid)] p-4 lg:w-72 ${isExpanded ? 'max-h-[40dvh] lg:max-h-none' : ''}`}>
                        <div className='flex items-center justify-between gap-3 border-b border-[var(--color-border)] pb-3'>
                            <h2 className='m-0 text-base font-semibold'>{selectedNode ? 'Node details' : 'Link details'}</h2>
                            <button
                                type='button'
                                aria-label='Close details'
                                title='Close details'
                                className='h-8 w-8 shrink-0 rounded border border-transparent bg-(--color-accent) p-0 text-white shadow-none hover:bg-(--color-accent-hover)'
                                onClick={() => {
                                    cyRef.current?.$('node.graph-node:selected, edge.graph-edge:selected').unselect();
                                    setSelection(null);
                                }}
                            >
                                <X size={16} aria-hidden='true' />
                            </button>
                        </div>
                        <dl className='m-0 flex-1 flex flex-col'>
                            {selectedNode && <>
                                <div className='flex-1'>
                                    <Detail label='ID' value={selectedNode.id} />
                                    <Detail label='Type' value={selectedNode.type} />
                                    <Detail label='Position X' value={selectedNode.positionX} />
                                    <Detail label='Position Y' value={selectedNode.positionY} />
                                    {selectedNode.resourceId && <Detail label='Resource' value={selectedNode.resourceId} />}
                                </div>

                                <button className='w-full bg-red-800' onClick={() => emitGraphAction(new GraphActionDeleteNode(selectedNode.id))}>
                                    Delete
                                </button>
                            </>}
                            {selectedEdge && <>
                                <div className='flex-1'>

                                    <Detail label='ID' value={selectedEdge.id} />
                                    <Detail label='Source' value={selectedEdge.source} />
                                    <Detail label='Source handle' value={selectedEdge.sourceHandle} />
                                    <Detail label='Target' value={selectedEdge.target} />
                                    <Detail label='Target handle' value={selectedEdge.targetHandle} />
                                    {selectedEdge.resourceId && <Detail label='Resource' value={selectedEdge.resourceId} />}
                                </div>
                                <button className='w-full bg-red-800' onClick={() => emitGraphAction(new GraphActionDeleteEdge(selectedEdge.id))}>
                                    Delete
                                </button>

                            </>}
                        </dl>
                    </aside>
                )}
            </div>
        </div>
    )
}

export default function ProjectGraph() {
    let params = useParams();
    let navigate = useNavigate();
    if (!params.projectId) {
        navigate('/');
        return null;
    }

    const { Tabs: tabs, Graph: { id: graphId } } = projectTabs(params.projectId);

    return (
        <Scaffold>
            <Tabs
                elements={tabs}
                actual={graphId}
            >
                <GraphController projectId={params.projectId}>
                    <Graph />
                </GraphController>
            </Tabs>
        </Scaffold>
    )
}


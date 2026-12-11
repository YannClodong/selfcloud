import { useRef } from 'react';
import projectTabs from './project_tabs';
import CytoscapeComponent from 'react-cytoscapejs';
import type { Core } from 'cytoscape';
import { useParams, useNavigate } from 'react-router';
import Scaffold from '~/components/scaffold';
import Tabs from '~/components/tabs';
import { GraphActionCreateNode, GraphActionUpdateNodePosition, GraphController, useGraphContext } from '~/state/graph.context';


export function Graph({ }: {}) {
    const [graphState, emitGraphAction] = useGraphContext()
    const cyRef = useRef<Core | null>(null);
    const emitRef = useRef(emitGraphAction);
    emitRef.current = emitGraphAction;

    return (
        <>
            <CytoscapeComponent
                elements={[
                    ...Object.values(graphState.nodes).map(node => ({ data: { id: node.id, type: "node", data: node }, position: { x: node.positionX, y: node.positionY } })),
                    ...Object.values(graphState.edges).map(edge => ({ data: { id: edge.id, source: edge.source, target: edge.target, type: "edge", data: edge } }))
                ]}
                stylesheet={[
                    {
                        selector: 'node',
                        style: {
                            label: '',
                            shape: 'round-rectangle',
                            'background-color': '#2563eb',
                            color: '#ffffff',
                            width: 100,
                            height: 50,
                            'text-valign': 'center',
                            'text-halign': 'center',
                        },
                    },
                ]}
                cy={cy => {
                    if (cyRef.current === cy) return;
                    cyRef.current = cy;
                    cy.on('dragfree', 'node', event => {
                        const node = event.target;
                        const position = node.position();
                        emitRef.current(new GraphActionUpdateNodePosition(node.id(), position.x, position.y));
                    });
                }}
                className='w-full h-[min(60vh,40rem)] min-h-[20rem] border border-[var(--color-border)] bg-[var(--color-surface-solid)]'
            />
            <button onClick={() => emitGraphAction(new GraphActionCreateNode({
                positionX: 100,
                positionY: 100,
                type: "default"
            }))}>Create Node</button>
        </>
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


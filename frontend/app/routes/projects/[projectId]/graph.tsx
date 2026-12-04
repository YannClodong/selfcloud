import { useState } from 'react';
import CytoscapeComponent from 'react-cytoscapejs';
import { useParams, useNavigate } from 'react-router';
import { useProjectGraph } from '~/state/project_graph';


export default function ProjectGraph() {
    let params = useParams();
    let navigate = useNavigate();
    if (!params.projectId) {
        navigate('/');
        return null;
    }
    const graphService = useProjectGraph(params.projectId);
    let [elements, setElements] = useState<cytoscape.ElementDefinition[]>([]);

    graphService.observable.subscribe(({ nodes, edges }) => {
        const newElements: cytoscape.ElementDefinition[] = [
            ...Object.values(nodes).map(node => ({ data: { id: node.id } })),
            ...Object.values(edges).map(edge => ({ data: { id: edge.id, source: edge.source, target: edge.target } }))
        ];
        setElements(newElements);
    });

    return (
        <CytoscapeComponent
            elements={elements}
            className='w-full h-full'
        />
    )
}
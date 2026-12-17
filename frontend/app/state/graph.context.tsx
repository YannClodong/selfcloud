import { createContext, useState, useRef, useEffect, useContext } from "react";
import { client, type Create_GraphNode, type CreateGraphEdgeBody, type Graph_Event } from "~/services/api";
import type { GraphState } from "~/services/graph_service";

const fullRefreshInterval = 1000;

export interface GraphAction {
    HttpRequest(projectId: string): Promise<Graph_Event>
}

export class GraphActionCreateNode implements GraphAction {
    constructor(private node: Create_GraphNode) {}

    async HttpRequest(projectId: string): Promise<Graph_Event> {
        return client.createGraphNode({
            body: this.node,
            path: {
                projectId: projectId
            }
        })
    }
}

export class GraphActionUpdateNodePosition implements GraphAction {
    constructor(public nodeId: string, public positionX: number, public positionY: number) {}

    async HttpRequest(projectId: string): Promise<Graph_Event> {
        return client.updateGraphNodePosition({
            path: { projectId, nodeId: this.nodeId },
            body: { positionX: this.positionX, positionY: this.positionY }
        });
    }
}

export class GraphActionCreateEdge implements GraphAction {
    constructor(private edge: CreateGraphEdgeBody) {}

    async HttpRequest(projectId: string): Promise<Graph_Event> {
        return client.createGraphEdge({ path: { projectId }, body: this.edge });
    }
}

export class GraphActionDeleteNode implements GraphAction {
    constructor(private nodeId: string) {}

    async HttpRequest(projectId: string): Promise<Graph_Event> {
        return client.deleteGraphNode({
            path: { projectId, nodeId: this.nodeId }
        })
    }
}

export class GraphActionDeleteEdge implements GraphAction {
    constructor(private edgeId: string) {}

    async HttpRequest(projectId: string): Promise<Graph_Event> {
        return client.deleteGraphEdge({
            path: { projectId, edgeId: this.edgeId }
        });
    }
}

export type GraphActionEmitter = (action: GraphAction) => void;

export const GraphContext = createContext<[GraphState, GraphActionEmitter]>([{ nodes: {}, edges: {} }, (_: GraphAction) => { }]);
export function useGraphContext() {
    const context = useContext(GraphContext);
    if (!context) {
        throw new Error("useGraphContext must be used within a GraphController");
    }
    return context;
}

export function applyGraphEvent(state: GraphState, event: Graph_Event): GraphState {
    const nodes = { ...state.nodes };
    const edges = { ...state.edges };
    for (const id of event.deleted_nodes ?? []) delete nodes[id];
    for (const id of event.deleted_edges ?? []) delete edges[id];
    for (const node of event.nodes ?? []) nodes[node.id] = node;
    for (const edge of event.edges ?? []) edges[edge.id] = edge;
    return { nodes, edges };
}

export function GraphController({ projectId, children }: { projectId: string, children: React.ReactNode }) {
    const [graphState, setGraphState] = useState<GraphState>({ nodes: {}, edges: {} });
    const [actionError, setActionError] = useState(false);
    const refreshRef = useRef<(() => Promise<void>) | null>(null);
    const requestVersion = useRef(0);
    const projectVersion = useRef(0);
    const pendingPositions = useRef(new Map<string, { positionX: number, positionY: number }>());
    const positionUpdates = useRef(new Map<string, Promise<void>>());

    useEffect(() => {
        let active = true;
        let timer: ReturnType<typeof setTimeout>;
        projectVersion.current++;
        setGraphState({ nodes: {}, edges: {} });

        const refresh = async () => {
            const version = ++requestVersion.current;
            const response = await client.getGraph({ path: { projectId } });
            if (active && version === requestVersion.current) {
                setGraphState({
                    nodes: Object.fromEntries(response.nodes.map(node => [node.id, { ...node, ...pendingPositions.current.get(node.id) }])),
                    edges: Object.fromEntries(response.edges.map(edge => [edge.id, edge]))
                });
            }
        };
        refreshRef.current = refresh;

        const poll = async () => {
            try {
                await refresh();
            } catch (error) {
                console.error(error);
            } finally {
                if (active) timer = setTimeout(poll, fullRefreshInterval);
            }
        };
        void poll();

        return () => {
            active = false;
            projectVersion.current++;
            requestVersion.current++;
            pendingPositions.current.clear();
            positionUpdates.current.clear();
            refreshRef.current = null;
            clearTimeout(timer);
        };
    }, [projectId]);

    const applyAction = async (action: GraphAction) => {
        const project = projectVersion.current;
        setActionError(false);
        if (action instanceof GraphActionUpdateNodePosition) {
            const position = { positionX: action.positionX, positionY: action.positionY };
            pendingPositions.current.set(action.nodeId, position);
            requestVersion.current++;
            setGraphState(prevState => {
                const node = prevState.nodes[action.nodeId];
                return node ? { ...prevState, nodes: { ...prevState.nodes, [node.id]: { ...node, ...position } } } : prevState;
            });

            const previous = positionUpdates.current.get(action.nodeId) ?? Promise.resolve();
            const update = previous.then(async () => {
                if (project !== projectVersion.current) return;
                try {
                    const event = await action.HttpRequest(projectId);
                    if (project !== projectVersion.current || pendingPositions.current.get(action.nodeId) !== position) return;
                    pendingPositions.current.delete(action.nodeId);
                    requestVersion.current++;
                    setGraphState(prevState => applyGraphEvent(prevState, event));
                    await refreshRef.current?.();
                } catch (error) {
                    console.error(error);
                    if (project === projectVersion.current && pendingPositions.current.get(action.nodeId) === position) {
                        setActionError(true);
                        pendingPositions.current.delete(action.nodeId);
                        requestVersion.current++;
                        await refreshRef.current?.().catch(console.error);
                    }
                }
            });
            positionUpdates.current.set(action.nodeId, update);
            await update;
            if (positionUpdates.current.get(action.nodeId) === update) positionUpdates.current.delete(action.nodeId);
            return;
        }
        try {
            const event = await action.HttpRequest(projectId);
            if (project !== projectVersion.current) return;
            requestVersion.current++;
            setGraphState(prevState => applyGraphEvent(prevState, event));
            await refreshRef.current?.();
        } catch (error) {
            console.error(error);
            if (project === projectVersion.current) setActionError(true);
        }
    };

    return (
        <GraphContext.Provider value={[graphState, applyAction]}>
            {children}
            {actionError && <p role="alert" className="text-red-700">Could not synchronize the graph. Please try again.</p>}
        </GraphContext.Provider>
    );
}
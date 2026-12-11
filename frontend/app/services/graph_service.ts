import type { Graph, Graph_Event, Graph_Node, Graph_Edge, Create_GraphNode } from "./api.generated";
import { client } from "./api";
import { BehaviorSubject, Observable } from "rxjs";
import { createSignal } from "@react-rxjs/utils";

export class TaskScheduler {
    _current?: Promise<void>;
    _nexts: (() => Promise<void>)[] = [];

    schedule(task: () => Promise<void>) {
        this._nexts.push(task);
        if (!this._current) {
            this._current = this._runNext();
        }
    }

    private async _runNext() {
        while (this._nexts.length > 0) {
            const next = this._nexts.shift()!;
            await next();
        }
        this._current = undefined;
    }
}

export type GraphState = {
    nodes: { [id: string]: Graph_Node }
    edges: { [id: string]: Graph_Edge }
}
export class ProjectGraphService {
    private _projectId: string;
    public get projectId(): string {
        return this._projectId;
    }

    private _updatedAt?: number;
    private _lastFullGraphLoad?: number;
    private _lastCronEventLoaded?: number;

    private _state: GraphState = { nodes: {}, edges: {} };
    private _setState: (state: GraphState) => void;

    private _taskScheduler = new TaskScheduler();

    private _observable: Observable<GraphState>;
    public get observable() {
        return this._observable;
    }
    private get loading(): boolean {
        return !!this._taskScheduler._current;
    }
    
    constructor(projectId: string) {
        this._projectId = projectId;
        const [stateChanged, setState] = createSignal<GraphState>();
        this._observable = stateChanged;
        this._setState = setState;
    }

    public async loadGraph() {
        this._taskScheduler.schedule(async () => {
            const graph = await client.getGraph({
                path: {
                    projectId: this._projectId,
                }
            });
            let changed = this._updatedAt !== graph.updated_at;

            this._state.nodes = Object.assign({}, this._state.nodes, Object.fromEntries(graph.nodes.map(node => [node.id, node])));
            this._state.edges = Object.assign({}, this._state.edges, Object.fromEntries(graph.edges.map(edge => [edge.id, edge])));
            this._lastFullGraphLoad = graph.timestamp;
            this._lastCronEventLoaded = graph.timestamp;
            this._updatedAt = graph.updated_at;

            if (changed) {
                this._setState(this._state);
            }
        });
    }

    private async _pullEvents() {
        this._taskScheduler.schedule(async () => {
            const events = await client.getGraphEvents({
                path: {
                    projectId: this._projectId,
                },
                query: {
                    since: this._lastCronEventLoaded || 0,
                }
            });
            events.sort((a, b) => a.timestamp - b.timestamp);
            for (const event of events) {
                this._handleEvent(event, { trigger_observable: false });
                this._lastCronEventLoaded = event.timestamp;
            }
            this._setState(this._state);
        });
    }

    private _handleEvent(event: Graph_Event, { trigger_observable = true }: { trigger_observable?: boolean } = {}) {
        for (const nodeId of event.deleted_nodes || []) {
            delete this._state.nodes[nodeId];
        }
        for (const edgeId of event.deleted_edges || []) {
            delete this._state.edges[edgeId];
        }
        this._state.edges = Object.assign({}, this._state.edges, Object.fromEntries((event.edges || []).map(edge => [edge.id, edge])));
        this._state.nodes = Object.assign({}, this._state.nodes, Object.fromEntries((event.nodes || []).map(node => [node.id, node])));
        if (trigger_observable) {
            this._setState(this._state);
        }
    }

    private async _updateGraph() {
        if (!this._lastFullGraphLoad || Date.now() - this._lastFullGraphLoad > 60000) {
            await this.loadGraph();
            return
        }
        if (!this._lastCronEventLoaded || Date.now() - this._lastCronEventLoaded > 1000) {
            await this._pullEvents();
        }
    }


    public async createNode(postionX: number, positionY: number) {
        const payload: Create_GraphNode = {
            positionX: postionX,
            positionY: positionY,
            type: "",
        }
        const event = await client.createGraphNode({
            path: {
                projectId: this._projectId,
            },
            body: payload
        });
        this._handleEvent(event, { trigger_observable: true });
    }
}

export default class GraphServiceCollection {
    private _projectServices: Record<string, ProjectGraphService> = {};
    
    public getProjectService(projectId: string) {
        let result = this._projectServices[projectId]
        if (!result) {
            result = new ProjectGraphService(projectId);
            this._projectServices[projectId] = result;
            result.loadGraph();
        }
        return result;
    }
}
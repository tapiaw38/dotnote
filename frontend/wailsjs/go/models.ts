export namespace account {
	
	export class AIUsageOutputData {
	    allowanceMicroUsd: number;
	    topUpMicroUsd: number;
	    totalMicroUsd: number;
	    usedMicroUsd: number;
	    remainingMicroUsd: number;
	    usedPercent: number;
	    nearLimit: boolean;
	    warningPercent: number;
	
	    static createFrom(source: any = {}) {
	        return new AIUsageOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.allowanceMicroUsd = source["allowanceMicroUsd"];
	        this.topUpMicroUsd = source["topUpMicroUsd"];
	        this.totalMicroUsd = source["totalMicroUsd"];
	        this.usedMicroUsd = source["usedMicroUsd"];
	        this.remainingMicroUsd = source["remainingMicroUsd"];
	        this.usedPercent = source["usedPercent"];
	        this.nearLimit = source["nearLimit"];
	        this.warningPercent = source["warningPercent"];
	    }
	}
	export class StorageOutputData {
	    quotaBytes: number;
	    usedBytes: number;
	    availableBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new StorageOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.quotaBytes = source["quotaBytes"];
	        this.usedBytes = source["usedBytes"];
	        this.availableBytes = source["availableBytes"];
	    }
	}
	export class SubscriptionOutputData {
	    state: string;
	    status: string;
	    gateway: string;
	    // Go type: time
	    accessUntil?: any;
	
	    static createFrom(source: any = {}) {
	        return new SubscriptionOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.status = source["status"];
	        this.gateway = source["gateway"];
	        this.accessUntil = this.convertValues(source["accessUntil"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PlanOutputData {
	    code: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new PlanOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	    }
	}
	export class IdentityOutputData {
	    id: string;
	    email: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new IdentityOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.email = source["email"];
	        this.name = source["name"];
	    }
	}
	export class AccountOutputData {
	    signedIn: boolean;
	    user: IdentityOutputData;
	    plan?: PlanOutputData;
	    entitlements: string[];
	    subscription?: SubscriptionOutputData;
	    // Go type: time
	    trialEndsAt?: any;
	    storage: StorageOutputData;
	    ai: AIUsageOutputData;
	
	    static createFrom(source: any = {}) {
	        return new AccountOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.signedIn = source["signedIn"];
	        this.user = this.convertValues(source["user"], IdentityOutputData);
	        this.plan = this.convertValues(source["plan"], PlanOutputData);
	        this.entitlements = source["entitlements"];
	        this.subscription = this.convertValues(source["subscription"], SubscriptionOutputData);
	        this.trialEndsAt = this.convertValues(source["trialEndsAt"], null);
	        this.storage = this.convertValues(source["storage"], StorageOutputData);
	        this.ai = this.convertValues(source["ai"], AIUsageOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AccountOutput {
	    data: AccountOutputData;
	
	    static createFrom(source: any = {}) {
	        return new AccountOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], AccountOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class EndpointsOutputData {
	    coreUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new EndpointsOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.coreUrl = source["coreUrl"];
	    }
	}
	export class EndpointsOutput {
	    data: EndpointsOutputData;
	
	    static createFrom(source: any = {}) {
	        return new EndpointsOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], EndpointsOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	export class SessionOutputData {
	    signedIn: boolean;
	    user: IdentityOutputData;
	    coreUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new SessionOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.signedIn = source["signedIn"];
	        this.user = this.convertValues(source["user"], IdentityOutputData);
	        this.coreUrl = source["coreUrl"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SessionOutput {
	    data: SessionOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SessionOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], SessionOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SignInChallengeOutputData {
	    userCode: string;
	    linkUrl: string;
	    interval: number;
	
	    static createFrom(source: any = {}) {
	        return new SignInChallengeOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.userCode = source["userCode"];
	        this.linkUrl = source["linkUrl"];
	        this.interval = source["interval"];
	    }
	}
	export class SignInChallengeOutput {
	    data: SignInChallengeOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SignInChallengeOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], SignInChallengeOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SignInPollOutputData {
	    pending: boolean;
	    signedIn: boolean;
	    user: IdentityOutputData;
	    coreUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new SignInPollOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pending = source["pending"];
	        this.signedIn = source["signedIn"];
	        this.user = this.convertValues(source["user"], IdentityOutputData);
	        this.coreUrl = source["coreUrl"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SignInPollOutput {
	    data: SignInPollOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SignInPollOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], SignInPollOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class StorageCheckOutputData {
	    ready: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StorageCheckOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ready = source["ready"];
	    }
	}
	export class StorageCheckOutput {
	    data: StorageCheckOutputData;
	
	    static createFrom(source: any = {}) {
	        return new StorageCheckOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StorageCheckOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	

}

export namespace agent {
	
	export class AcceptOutput {
	    data: library.NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new AcceptOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], library.NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ActivityOutputData {
	    name: string;
	    type: string;
	    noteId?: string;
	    sessionId: string;
	    at: number;
	
	    static createFrom(source: any = {}) {
	        return new ActivityOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.noteId = source["noteId"];
	        this.sessionId = source["sessionId"];
	        this.at = source["at"];
	    }
	}
	export class ApproveOutput {
	    data: foldersync.LinkResultOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ApproveOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], foldersync.LinkResultOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ClientOutputData {
	    id: string;
	    name: string;
	    project: string;
	    connectedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new ClientOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.project = source["project"];
	        this.connectedAt = source["connectedAt"];
	    }
	}
	export class ProposalSummaryOutputData {
	    id: string;
	    notebookId: string;
	    noteId?: string;
	    title: string;
	    kind: string;
	    name: string;
	    sessionId: string;
	    createdAt: number;
	    busy: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProposalSummaryOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.notebookId = source["notebookId"];
	        this.noteId = source["noteId"];
	        this.title = source["title"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.sessionId = source["sessionId"];
	        this.createdAt = source["createdAt"];
	        this.busy = source["busy"];
	    }
	}
	export class StateOutputData {
	    enabled: boolean;
	    socketPath: string;
	    books: string[];
	    writes: boolean;
	    directWrite: boolean;
	    shareCustomTemplates: boolean;
	    restoreOnLaunch: boolean;
	    clients: ClientOutputData[];
	    pending: ProposalSummaryOutputData[];
	    activity: ActivityOutputData[];
	    connectionSound: boolean;
	    proposalSound: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StateOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.socketPath = source["socketPath"];
	        this.books = source["books"];
	        this.writes = source["writes"];
	        this.directWrite = source["directWrite"];
	        this.shareCustomTemplates = source["shareCustomTemplates"];
	        this.restoreOnLaunch = source["restoreOnLaunch"];
	        this.clients = this.convertValues(source["clients"], ClientOutputData);
	        this.pending = this.convertValues(source["pending"], ProposalSummaryOutputData);
	        this.activity = this.convertValues(source["activity"], ActivityOutputData);
	        this.connectionSound = source["connectionSound"];
	        this.proposalSound = source["proposalSound"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ConfigureOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ConfigureOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FolderLinkOutputData {
	    folder: string;
	    files: number;
	    subfolders: string[];
	    exports: number;
	    name: string;
	    relink?: foldersync.RelinkPreviewOutputData;
	
	    static createFrom(source: any = {}) {
	        return new FolderLinkOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folder = source["folder"];
	        this.files = source["files"];
	        this.subfolders = source["subfolders"];
	        this.exports = source["exports"];
	        this.name = source["name"];
	        this.relink = this.convertValues(source["relink"], foldersync.RelinkPreviewOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GetStateOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetStateOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProposalOutputData {
	    id: string;
	    notebookId: string;
	    noteId?: string;
	    title: string;
	    kind: string;
	    before: string;
	    after: string;
	    templateId?: string;
	    name: string;
	    sessionId: string;
	    createdAt: number;
	    busy: boolean;
	    link?: FolderLinkOutputData;
	    linked: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProposalOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.notebookId = source["notebookId"];
	        this.noteId = source["noteId"];
	        this.title = source["title"];
	        this.kind = source["kind"];
	        this.before = source["before"];
	        this.after = source["after"];
	        this.templateId = source["templateId"];
	        this.name = source["name"];
	        this.sessionId = source["sessionId"];
	        this.createdAt = source["createdAt"];
	        this.busy = source["busy"];
	        this.link = this.convertValues(source["link"], FolderLinkOutputData);
	        this.linked = source["linked"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ReviewOutput {
	    data: ProposalOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ReviewOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], ProposalOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SetConnectionSoundOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SetConnectionSoundOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SetProposalSoundOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SetProposalSoundOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace aiassistant {
	
	export class ProviderOutputData {
	    id: string;
	    name: string;
	    model: string;
	    fastModel: string;
	    url?: string;
	    auth?: string;
	    custom?: boolean;
	    configured: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProviderOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.model = source["model"];
	        this.fastModel = source["fastModel"];
	        this.url = source["url"];
	        this.auth = source["auth"];
	        this.custom = source["custom"];
	        this.configured = source["configured"];
	    }
	}
	export class StateOutputData {
	    active: string;
	    pending?: string;
	    suggestions: boolean;
	    linkedContext: boolean;
	    providers: ProviderOutputData[];
	    usageRemaining?: string;
	    usageReset?: string;
	
	    static createFrom(source: any = {}) {
	        return new StateOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.pending = source["pending"];
	        this.suggestions = source["suggestions"];
	        this.linkedContext = source["linkedContext"];
	        this.providers = this.convertValues(source["providers"], ProviderOutputData);
	        this.usageRemaining = source["usageRemaining"];
	        this.usageReset = source["usageReset"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GetStateOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetStateOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class RemoveOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new RemoveOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RewriteOutput {
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new RewriteOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}
	export class SaveOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SaveOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SetLinkedContextOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SetLinkedContextOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SetSuggestionsOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SetSuggestionsOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SuggestOutput {
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new SuggestOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}

}

export namespace attachments {
	
	export class AddAttachmentOutput {
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new AddAttachmentOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}
	export class AttachFileOutput {
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new AttachFileOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}
	export class SaveAttachmentOutput {
	    data: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SaveAttachmentOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}

}

export namespace backups {
	
	export class AutomaticStatusOutputData {
	    folder?: string;
	    file?: string;
	    enabled: boolean;
	    lastSaved?: number;
	    problem: string;
	    working: boolean;
	    paused: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AutomaticStatusOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folder = source["folder"];
	        this.file = source["file"];
	        this.enabled = source["enabled"];
	        this.lastSaved = source["lastSaved"];
	        this.problem = source["problem"];
	        this.working = source["working"];
	        this.paused = source["paused"];
	    }
	}
	export class ApplyAutomaticBackupOutput {
	    data: AutomaticStatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ApplyAutomaticBackupOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], AutomaticStatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class DisableAutomaticBackupOutput {
	    data: AutomaticStatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new DisableAutomaticBackupOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], AutomaticStatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GetAutomaticBackupOutput {
	    data: AutomaticStatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetAutomaticBackupOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], AutomaticStatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ReadBackupOutput {
	    data: library.LibraryOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ReadBackupOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], library.LibraryOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RestoreBackupOutput {
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new RestoreBackupOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}
	export class RunAutomaticBackupOutput {
	    data: AutomaticStatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new RunAutomaticBackupOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], AutomaticStatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace capture {
	
	export class ContextOutputData {
	    notebookId?: string;
	
	    static createFrom(source: any = {}) {
	        return new ContextOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	    }
	}
	export class GetCaptureContextOutput {
	    data: ContextOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetCaptureContextOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], ContextOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class QuickNoteOutputData {
	    id?: string;
	    title?: string;
	    notebookId?: string;
	    discarded: boolean;
	    created: boolean;
	
	    static createFrom(source: any = {}) {
	        return new QuickNoteOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.notebookId = source["notebookId"];
	        this.discarded = source["discarded"];
	        this.created = source["created"];
	    }
	}
	export class SubmitQuickNoteOutput {
	    data: QuickNoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SubmitQuickNoteOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], QuickNoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace cloudsync {
	
	export class StatusOutputData {
	    compressImages: boolean;
	    phase: string;
	    reason: string;
	    lastSyncedAt?: number;
	    pending: number;
	    conflicts: number;
	    skipped: number;
	
	    static createFrom(source: any = {}) {
	        return new StatusOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.compressImages = source["compressImages"];
	        this.phase = source["phase"];
	        this.reason = source["reason"];
	        this.lastSyncedAt = source["lastSyncedAt"];
	        this.pending = source["pending"];
	        this.conflicts = source["conflicts"];
	        this.skipped = source["skipped"];
	    }
	}
	export class CancelSyncSetupOutput {
	    data: StatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new CancelSyncSetupOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CodeOutputData {
	    recoveryCode: string;
	
	    static createFrom(source: any = {}) {
	        return new CodeOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.recoveryCode = source["recoveryCode"];
	    }
	}
	export class ConfirmSyncSetupOutput {
	    data: StatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ConfirmSyncSetupOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DeleteCloudCopyOutput {
	    data: StatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new DeleteCloudCopyOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DeleteUnusedData {
	    deleted: number;
	    skipped: number;
	    freedBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new DeleteUnusedData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.deleted = source["deleted"];
	        this.skipped = source["skipped"];
	        this.freedBytes = source["freedBytes"];
	    }
	}
	export class DeleteUnusedImagesOutput {
	    data: DeleteUnusedData;
	
	    static createFrom(source: any = {}) {
	        return new DeleteUnusedImagesOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], DeleteUnusedData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DisableSyncOutput {
	    data: StatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new DisableSyncOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GetSyncStatusOutput {
	    data: StatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetSyncStatusOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class JoinSyncOutput {
	    data: StatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new JoinSyncOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class UnusedImage {
	    entityId: string;
	    revision: number;
	    sizeBytes: number;
	    since: number;
	    attachmentId: string;
	    noteTitle: string;
	
	    static createFrom(source: any = {}) {
	        return new UnusedImage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entityId = source["entityId"];
	        this.revision = source["revision"];
	        this.sizeBytes = source["sizeBytes"];
	        this.since = source["since"];
	        this.attachmentId = source["attachmentId"];
	        this.noteTitle = source["noteTitle"];
	    }
	}
	export class UnusedImagesData {
	    count: number;
	    bytes: number;
	    items: UnusedImage[];
	
	    static createFrom(source: any = {}) {
	        return new UnusedImagesData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.count = source["count"];
	        this.bytes = source["bytes"];
	        this.items = this.convertValues(source["items"], UnusedImage);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ListUnusedImagesOutput {
	    data: UnusedImagesData;
	
	    static createFrom(source: any = {}) {
	        return new ListUnusedImagesOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], UnusedImagesData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ResumeSyncOutput {
	    data: StatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ResumeSyncOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SetSyncImageCompressionOutput {
	    data: StatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SetSyncImageCompressionOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SetupOutputData {
	    mode: string;
	    recoveryCode?: string;
	
	    static createFrom(source: any = {}) {
	        return new SetupOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.recoveryCode = source["recoveryCode"];
	    }
	}
	export class ShowSyncRecoveryCodeOutput {
	    data: CodeOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ShowSyncRecoveryCodeOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], CodeOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class StartSyncSetupOutput {
	    data: SetupOutputData;
	
	    static createFrom(source: any = {}) {
	        return new StartSyncSetupOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], SetupOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SyncNowOutput {
	    data: StatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SyncNowOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class UnusedImageRef {
	    entityId: string;
	    revision: number;
	
	    static createFrom(source: any = {}) {
	        return new UnusedImageRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entityId = source["entityId"];
	        this.revision = source["revision"];
	    }
	}

}

export namespace codelinks {
	
	export class CodeEditorSettingsOutputData {
	    editor: string;
	    terminal: string;
	    command: string;
	
	    static createFrom(source: any = {}) {
	        return new CodeEditorSettingsOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.editor = source["editor"];
	        this.terminal = source["terminal"];
	        this.command = source["command"];
	    }
	}
	export class EditorOutputData {
	    settings: CodeEditorSettingsOutputData;
	    editors: string[];
	    terminals: string[];
	
	    static createFrom(source: any = {}) {
	        return new EditorOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.settings = this.convertValues(source["settings"], CodeEditorSettingsOutputData);
	        this.editors = source["editors"];
	        this.terminals = source["terminals"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EditorOutput {
	    data: EditorOutputData;
	
	    static createFrom(source: any = {}) {
	        return new EditorOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], EditorOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class FolderOutputData {
	    folder: string;
	    linked: boolean;
	    inherited: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FolderOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folder = source["folder"];
	        this.linked = source["linked"];
	        this.inherited = source["inherited"];
	    }
	}
	export class FolderOutput {
	    data: FolderOutputData;
	
	    static createFrom(source: any = {}) {
	        return new FolderOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], FolderOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace foldersync {
	
	export class FileStateOutputData {
	    noteId: string;
	    hash: string;
	    conflict?: boolean;
	    missing?: boolean;
	    skip?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileStateOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.noteId = source["noteId"];
	        this.hash = source["hash"];
	        this.conflict = source["conflict"];
	        this.missing = source["missing"];
	        this.skip = source["skip"];
	    }
	}
	export class BindingOutputData {
	    notebookId: string;
	    folder: string;
	    only?: string[];
	    files: Record<string, FileStateOutputData>;
	    conflicts: number;
	    lastError?: string;
	    state?: string;
	    branch?: string;
	
	    static createFrom(source: any = {}) {
	        return new BindingOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	        this.folder = source["folder"];
	        this.only = source["only"];
	        this.files = this.convertValues(source["files"], FileStateOutputData, true);
	        this.conflicts = source["conflicts"];
	        this.lastError = source["lastError"];
	        this.state = source["state"];
	        this.branch = source["branch"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CandidateOutputData {
	    folder: string;
	    matched: number;
	    identical: number;
	    total: number;
	    preferred: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CandidateOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folder = source["folder"];
	        this.matched = source["matched"];
	        this.identical = source["identical"];
	        this.total = source["total"];
	        this.preferred = source["preferred"];
	    }
	}
	export class RelinkPreviewOutputData {
	    previous: string;
	    folder: string;
	    known: number;
	    matched: number;
	    created: number;
	    updated: number;
	    edited: number;
	    imported: number;
	    conflicts: number;
	    subfolders: string[];
	
	    static createFrom(source: any = {}) {
	        return new RelinkPreviewOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.previous = source["previous"];
	        this.folder = source["folder"];
	        this.known = source["known"];
	        this.matched = source["matched"];
	        this.created = source["created"];
	        this.updated = source["updated"];
	        this.edited = source["edited"];
	        this.imported = source["imported"];
	        this.conflicts = source["conflicts"];
	        this.subfolders = source["subfolders"];
	    }
	}
	export class CheckRelinkOutput {
	    data: RelinkPreviewOutputData;
	
	    static createFrom(source: any = {}) {
	        return new CheckRelinkOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], RelinkPreviewOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DisableOutput {
	    data: BindingOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new DisableOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], BindingOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EnableOutput {
	    data: BindingOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new EnableOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], BindingOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class LinkResultOutputData {
	    notebookId: string;
	    created: string[];
	    imported: number;
	    conflicts: number;
	
	    static createFrom(source: any = {}) {
	        return new LinkResultOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	        this.created = source["created"];
	        this.imported = source["imported"];
	        this.conflicts = source["conflicts"];
	    }
	}
	export class RecreateFileOutput {
	    data: BindingOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new RecreateFileOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], BindingOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RelinkOutput {
	    data: LinkResultOutputData;
	
	    static createFrom(source: any = {}) {
	        return new RelinkOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], LinkResultOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SkipNoteOutput {
	    data: BindingOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new SkipNoteOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], BindingOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class StatusOutput {
	    data: BindingOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new StatusOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], BindingOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SuggestOutput {
	    data: CandidateOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new SuggestOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], CandidateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace htmlexport {
	
	export class ExportNotebookHTMLOutput {
	    data: number;
	
	    static createFrom(source: any = {}) {
	        return new ExportNotebookHTMLOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}
	export class RenderPageHTMLOutput {
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new RenderPageHTMLOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}

}

export namespace library {
	
	export class BacklinkLineOutputData {
	    line: number;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new BacklinkLineOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.line = source["line"];
	        this.text = source["text"];
	    }
	}
	export class BacklinkOutputData {
	    noteId: string;
	    title: string;
	    notebookId?: string;
	    lines: BacklinkLineOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new BacklinkOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.noteId = source["noteId"];
	        this.title = source["title"];
	        this.notebookId = source["notebookId"];
	        this.lines = this.convertValues(source["lines"], BacklinkLineOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NoteOriginOutputData {
	    client: string;
	    project: string;
	    branch: string;
	    commit: string;
	    at: number;
	
	    static createFrom(source: any = {}) {
	        return new NoteOriginOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.client = source["client"];
	        this.project = source["project"];
	        this.branch = source["branch"];
	        this.commit = source["commit"];
	        this.at = source["at"];
	    }
	}
	export class RevisionOutputData {
	    title: string;
	    body: string;
	    updatedAt: number;
	    savedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new RevisionOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.body = source["body"];
	        this.updatedAt = source["updatedAt"];
	        this.savedAt = source["savedAt"];
	    }
	}
	export class PublishedOutputData {
	    gistId: string;
	    url: string;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new PublishedOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gistId = source["gistId"];
	        this.url = source["url"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class NoteOutputData {
	    id: string;
	    notebookId?: string;
	    title: string;
	    body: string;
	    tags: string[];
	    status: string;
	    updatedAt: number;
	    pinned?: boolean;
	    sourceTemplateId?: string;
	    createdAt?: number;
	    deletedAt?: number;
	    agentUnread?: boolean;
	    published?: PublishedOutputData;
	    order?: number;
	    revisions?: RevisionOutputData[];
	    conflictCopy?: boolean;
	    origin?: NoteOriginOutputData;
	
	    static createFrom(source: any = {}) {
	        return new NoteOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.notebookId = source["notebookId"];
	        this.title = source["title"];
	        this.body = source["body"];
	        this.tags = source["tags"];
	        this.status = source["status"];
	        this.updatedAt = source["updatedAt"];
	        this.pinned = source["pinned"];
	        this.sourceTemplateId = source["sourceTemplateId"];
	        this.createdAt = source["createdAt"];
	        this.deletedAt = source["deletedAt"];
	        this.agentUnread = source["agentUnread"];
	        this.published = this.convertValues(source["published"], PublishedOutputData);
	        this.order = source["order"];
	        this.revisions = this.convertValues(source["revisions"], RevisionOutputData);
	        this.conflictCopy = source["conflictCopy"];
	        this.origin = this.convertValues(source["origin"], NoteOriginOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BulkUndoOutputData {
	    notes: NoteOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new BulkUndoOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notes = this.convertValues(source["notes"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BulkUpdateOutput {
	    data: BulkUndoOutputData;
	
	    static createFrom(source: any = {}) {
	        return new BulkUpdateOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], BulkUndoOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CreateNoteFromTemplateOutput {
	    data: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new CreateNoteFromTemplateOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CreateNoteOutput {
	    data: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new CreateNoteOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NotebookOutputData {
	    id: string;
	    name: string;
	    parentId?: string;
	    icon?: string;
	    order?: number;
	
	    static createFrom(source: any = {}) {
	        return new NotebookOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.parentId = source["parentId"];
	        this.icon = source["icon"];
	        this.order = source["order"];
	    }
	}
	export class CreateNotebookFromTemplateOutput {
	    data: NotebookOutputData;
	
	    static createFrom(source: any = {}) {
	        return new CreateNotebookFromTemplateOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NotebookOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DayActivityOutputData {
	    created: number;
	    edited: number;
	
	    static createFrom(source: any = {}) {
	        return new DayActivityOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.created = source["created"];
	        this.edited = source["edited"];
	    }
	}
	export class DuplicateNoteOutput {
	    data: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new DuplicateNoteOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class IndexStatusOutput {
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new IndexStatusOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}
	export class TemplateOutputData {
	    id: string;
	    title: string;
	    body: string;
	    category?: string;
	    status?: string;
	    meta?: Record<string, any>;
	    agentInstructions?: string;
	
	    static createFrom(source: any = {}) {
	        return new TemplateOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.body = source["body"];
	        this.category = source["category"];
	        this.status = source["status"];
	        this.meta = source["meta"];
	        this.agentInstructions = source["agentInstructions"];
	    }
	}
	export class LibraryOutputData {
	    notebooks: NotebookOutputData[];
	    notes: NoteOutputData[];
	    templates?: TemplateOutputData[];
	    activity?: Record<string, DayActivityOutputData>;
	    activityDay?: string;
	    activityIds?: string[];
	
	    static createFrom(source: any = {}) {
	        return new LibraryOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebooks = this.convertValues(source["notebooks"], NotebookOutputData);
	        this.notes = this.convertValues(source["notes"], NoteOutputData);
	        this.templates = this.convertValues(source["templates"], TemplateOutputData);
	        this.activity = this.convertValues(source["activity"], DayActivityOutputData, true);
	        this.activityDay = source["activityDay"];
	        this.activityIds = source["activityIds"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ListBacklinksOutput {
	    data: BacklinkOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new ListBacklinksOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], BacklinkOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NotebookTemplateNoteOutputData {
	    book: string;
	    title: string;
	    body: string;
	    tags?: string[];
	
	    static createFrom(source: any = {}) {
	        return new NotebookTemplateNoteOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.book = source["book"];
	        this.title = source["title"];
	        this.body = source["body"];
	        this.tags = source["tags"];
	    }
	}
	export class NotebookTemplateBookOutputData {
	    key?: string;
	    name: string;
	    icon?: string;
	    order?: number;
	
	    static createFrom(source: any = {}) {
	        return new NotebookTemplateBookOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.icon = source["icon"];
	        this.order = source["order"];
	    }
	}
	export class NotebookTemplateOutputData {
	    id: string;
	    title: string;
	    description: string;
	    notebook: NotebookTemplateBookOutputData;
	    children: NotebookTemplateBookOutputData[];
	    tags: string[];
	    notes: NotebookTemplateNoteOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new NotebookTemplateOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.notebook = this.convertValues(source["notebook"], NotebookTemplateBookOutputData);
	        this.children = this.convertValues(source["children"], NotebookTemplateBookOutputData);
	        this.tags = source["tags"];
	        this.notes = this.convertValues(source["notes"], NotebookTemplateNoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ListNotebookTemplatesOutput {
	    data: NotebookTemplateOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new ListNotebookTemplatesOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NotebookTemplateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ListTemplatesOutput {
	    data: TemplateOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new ListTemplatesOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], TemplateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LoadLibraryOutput {
	    data: LibraryOutputData;
	
	    static createFrom(source: any = {}) {
	        return new LoadLibraryOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], LibraryOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MarkNoteAgentUnreadOutput {
	    data: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new MarkNoteAgentUnreadOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MoveNoteOutput {
	    data: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new MoveNoteOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	
	
	
	export class ReorderNotebookOutput {
	    data: number;
	
	    static createFrom(source: any = {}) {
	        return new ReorderNotebookOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}
	export class RestoreNoteOutput {
	    data: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new RestoreNoteOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SavedEditOutputData {
	    note: NoteOutputData;
	    copy?: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SavedEditOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.note = this.convertValues(source["note"], NoteOutputData);
	        this.copy = this.convertValues(source["copy"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SaveNoteEditOutput {
	    data: SavedEditOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SaveNoteEditOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], SavedEditOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SearchTermOutputData {
	    field: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new SearchTermOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.field = source["field"];
	        this.value = source["value"];
	    }
	}
	export class SearchNotesOutput {
	    data: NoteOutputData[];
	    terms: SearchTermOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new SearchNotesOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	        this.terms = this.convertValues(source["terms"], SearchTermOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SetNotePinnedOutput {
	    data: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SetNotePinnedOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SetNoteStatusOutput {
	    data: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SetNoteStatusOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SetNoteTagsOutput {
	    data: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new SetNoteTagsOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class TrashNoteOutput {
	    data: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new TrashNoteOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class UpdateNoteBodyOutput {
	    data: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new UpdateNoteBodyOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class UpdateNoteOutput {
	    data: NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new UpdateNoteOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace libraryio {
	
	export class ExportResultOutputData {
	    folder?: string;
	    file?: string;
	    count: number;
	    attachments: number;
	    missingAttachments: number;
	
	    static createFrom(source: any = {}) {
	        return new ExportResultOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folder = source["folder"];
	        this.file = source["file"];
	        this.count = source["count"];
	        this.attachments = source["attachments"];
	        this.missingAttachments = source["missingAttachments"];
	    }
	}
	export class ExportMarkdownFileOutput {
	    data: ExportResultOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ExportMarkdownFileOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], ExportResultOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ExportMarkdownTreeOutput {
	    data: ExportResultOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ExportMarkdownTreeOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], ExportResultOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ImportMarkdownFileOutput {
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportMarkdownFileOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}
	export class ImportMarkdownFolderOutput {
	    data: number;
	
	    static createFrom(source: any = {}) {
	        return new ImportMarkdownFolderOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}

}

export namespace localapi {
	
	export class StateOutputData {
	    enabled: boolean;
	    port: number;
	    readOnly: boolean;
	    token: string;
	    addr: string;
	    running: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StateOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.port = source["port"];
	        this.readOnly = source["readOnly"];
	        this.token = source["token"];
	        this.addr = source["addr"];
	        this.running = source["running"];
	    }
	}
	export class ConfigureOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ConfigureOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GetStateOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetStateOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RegenerateTokenOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new RegenerateTokenOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace markdown {
	
	export class HeadingOutputData {
	    id: string;
	    text: string;
	    line: number;
	    level: number;
	
	    static createFrom(source: any = {}) {
	        return new HeadingOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.text = source["text"];
	        this.line = source["line"];
	        this.level = source["level"];
	    }
	}
	export class OutlineOutput {
	    data: HeadingOutputData[];
	
	    static createFrom(source: any = {}) {
	        return new OutlineOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], HeadingOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RenderNoteOutput {
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new RenderNoteOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}
	export class RenderOutput {
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new RenderOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}

}

export namespace profiledata {
	
	export class OnboardingOutputData {
	    hidden: boolean;
	    completed: string[];
	
	    static createFrom(source: any = {}) {
	        return new OnboardingOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hidden = source["hidden"];
	        this.completed = source["completed"];
	    }
	}
	export class GetOnboardingOutput {
	    data: OnboardingOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetOnboardingOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], OnboardingOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GetUIStateOutput {
	    data: Record<string, Array<number>>;
	
	    static createFrom(source: any = {}) {
	        return new GetUIStateOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}
	export class ShortcutBindingOutputData {
	    context: string;
	    keys: string;
	
	    static createFrom(source: any = {}) {
	        return new ShortcutBindingOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.context = source["context"];
	        this.keys = source["keys"];
	    }
	}
	export class WorkspaceSettingsOutputData {
	    order: string;
	    fontSize: number;
	    previewFontSize: number;
	    fontFamily: string;
	    fontWeight: string;
	    lineHeight: number;
	    spellcheck: boolean;
	    wrap: boolean;
	    highlightActiveLine: boolean;
	    cursorScrollMargin?: number;
	    cursorStyle?: string;
	    statusBars: boolean;
	    defaultNotebook?: string;
	    shortcuts: Record<string, ShortcutBindingOutputData>;
	    wrapMode?: string;
	    vimMode?: boolean;
	    vimRelativeLineNumbers?: boolean;
	    vimSystemClipboard: boolean;
	    vimMappings?: string;
	    pdfPageSize?: string;
	    inlineImageWidgets: boolean;
	    hideTableToolbar?: boolean;
	    hideAgentChanges?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceSettingsOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.order = source["order"];
	        this.fontSize = source["fontSize"];
	        this.previewFontSize = source["previewFontSize"];
	        this.fontFamily = source["fontFamily"];
	        this.fontWeight = source["fontWeight"];
	        this.lineHeight = source["lineHeight"];
	        this.spellcheck = source["spellcheck"];
	        this.wrap = source["wrap"];
	        this.highlightActiveLine = source["highlightActiveLine"];
	        this.cursorScrollMargin = source["cursorScrollMargin"];
	        this.cursorStyle = source["cursorStyle"];
	        this.statusBars = source["statusBars"];
	        this.defaultNotebook = source["defaultNotebook"];
	        this.shortcuts = this.convertValues(source["shortcuts"], ShortcutBindingOutputData, true);
	        this.wrapMode = source["wrapMode"];
	        this.vimMode = source["vimMode"];
	        this.vimRelativeLineNumbers = source["vimRelativeLineNumbers"];
	        this.vimSystemClipboard = source["vimSystemClipboard"];
	        this.vimMappings = source["vimMappings"];
	        this.pdfPageSize = source["pdfPageSize"];
	        this.inlineImageWidgets = source["inlineImageWidgets"];
	        this.hideTableToolbar = source["hideTableToolbar"];
	        this.hideAgentChanges = source["hideAgentChanges"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GetWorkspaceSettingsOutput {
	    data: WorkspaceSettingsOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetWorkspaceSettingsOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], WorkspaceSettingsOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class UpdateOnboardingOutput {
	    data: OnboardingOutputData;
	
	    static createFrom(source: any = {}) {
	        return new UpdateOnboardingOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], OnboardingOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class UpdateWorkspaceSettingsOutput {
	    data: WorkspaceSettingsOutputData;
	
	    static createFrom(source: any = {}) {
	        return new UpdateWorkspaceSettingsOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], WorkspaceSettingsOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace publish {
	
	export class StateOutputData {
	    configured: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StateOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.configured = source["configured"];
	    }
	}
	export class ConnectOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ConnectOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DisconnectOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new DisconnectOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GetStateOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetStateOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PublishOutput {
	    data: library.NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new PublishOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], library.NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class UnpublishOutput {
	    data: library.NoteOutputData;
	
	    static createFrom(source: any = {}) {
	        return new UnpublishOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], library.NoteOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace shortcuts {
	
	export class StatusOutputData {
	    available: boolean;
	    message: string;
	    showHideCommand: string;
	    quickNoteCommand: string;
	    showHideAccel: string;
	    quickNoteAccel: string;
	
	    static createFrom(source: any = {}) {
	        return new StatusOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.message = source["message"];
	        this.showHideCommand = source["showHideCommand"];
	        this.quickNoteCommand = source["quickNoteCommand"];
	        this.showHideAccel = source["showHideAccel"];
	        this.quickNoteAccel = source["quickNoteAccel"];
	    }
	}
	export class GetStatusOutput {
	    data: StatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetStatusOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RegisterOutput {
	    data: StatusOutputData;
	
	    static createFrom(source: any = {}) {
	        return new RegisterOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StatusOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace terminal {
	
	export class StateOutputData {
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StateOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	    }
	}
	export class ConfigureOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new ConfigureOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GetStateOutput {
	    data: StateOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetStateOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], StateOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace wailsadapter {
	
	export class AcceptProposalRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new AcceptProposalRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	export class AccountEndpointsRequest {
	    coreUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountEndpointsRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.coreUrl = source["coreUrl"];
	    }
	}
	export class AddAttachmentRequest {
	    name: string;
	    data: number[];
	
	    static createFrom(source: any = {}) {
	        return new AddAttachmentRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.data = source["data"];
	    }
	}
	export class AddNotebookRequest {
	    id: string;
	    name: string;
	    parentId?: string;
	    icon?: string;
	    order?: number;
	
	    static createFrom(source: any = {}) {
	        return new AddNotebookRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.parentId = source["parentId"];
	        this.icon = source["icon"];
	        this.order = source["order"];
	    }
	}
	export class ApproveProposalRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new ApproveProposalRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	export class AttachFileRequest {
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new AttachFileRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	    }
	}
	export class BulkOperationRequest {
	    kind: string;
	    notebookId?: string;
	    tag?: string;
	    status?: string;
	    pinned?: boolean;
	    ids?: string[];
	
	    static createFrom(source: any = {}) {
	        return new BulkOperationRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.notebookId = source["notebookId"];
	        this.tag = source["tag"];
	        this.status = source["status"];
	        this.pinned = source["pinned"];
	        this.ids = source["ids"];
	    }
	}
	export class NoteOriginRequest {
	    client: string;
	    project: string;
	    branch: string;
	    commit: string;
	    at: number;
	
	    static createFrom(source: any = {}) {
	        return new NoteOriginRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.client = source["client"];
	        this.project = source["project"];
	        this.branch = source["branch"];
	        this.commit = source["commit"];
	        this.at = source["at"];
	    }
	}
	export class RevisionRequest {
	    title: string;
	    body: string;
	    updatedAt: number;
	    savedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new RevisionRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.body = source["body"];
	        this.updatedAt = source["updatedAt"];
	        this.savedAt = source["savedAt"];
	    }
	}
	export class PublishedRequest {
	    gistId: string;
	    url: string;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new PublishedRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gistId = source["gistId"];
	        this.url = source["url"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class RestoredNoteRequest {
	    id: string;
	    notebookId?: string;
	    title: string;
	    body: string;
	    tags: string[];
	    status: string;
	    updatedAt: number;
	    pinned?: boolean;
	    sourceTemplateId?: string;
	    createdAt?: number;
	    deletedAt?: number;
	    agentUnread?: boolean;
	    published?: PublishedRequest;
	    order?: number;
	    revisions?: RevisionRequest[];
	    conflictCopy?: boolean;
	    origin?: NoteOriginRequest;
	
	    static createFrom(source: any = {}) {
	        return new RestoredNoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.notebookId = source["notebookId"];
	        this.title = source["title"];
	        this.body = source["body"];
	        this.tags = source["tags"];
	        this.status = source["status"];
	        this.updatedAt = source["updatedAt"];
	        this.pinned = source["pinned"];
	        this.sourceTemplateId = source["sourceTemplateId"];
	        this.createdAt = source["createdAt"];
	        this.deletedAt = source["deletedAt"];
	        this.agentUnread = source["agentUnread"];
	        this.published = this.convertValues(source["published"], PublishedRequest);
	        this.order = source["order"];
	        this.revisions = this.convertValues(source["revisions"], RevisionRequest);
	        this.conflictCopy = source["conflictCopy"];
	        this.origin = this.convertValues(source["origin"], NoteOriginRequest);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BulkRestoreRequest {
	    notes: RestoredNoteRequest[];
	
	    static createFrom(source: any = {}) {
	        return new BulkRestoreRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notes = this.convertValues(source["notes"], RestoredNoteRequest);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BulkUpdateRequest {
	    ids: string[];
	    op: BulkOperationRequest;
	
	    static createFrom(source: any = {}) {
	        return new BulkUpdateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ids = source["ids"];
	        this.op = this.convertValues(source["op"], BulkOperationRequest);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CancelSuggestionRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new CancelSuggestionRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	export class CheckRelinkRequest {
	    notebookId: string;
	    folder: string;
	
	    static createFrom(source: any = {}) {
	        return new CheckRelinkRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	        this.folder = source["folder"];
	    }
	}
	export class DialogFilter {
	    name: string;
	    pattern: string;
	
	    static createFrom(source: any = {}) {
	        return new DialogFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.pattern = source["pattern"];
	    }
	}
	export class ChooseFileRequest {
	    filters: DialogFilter[];
	
	    static createFrom(source: any = {}) {
	        return new ChooseFileRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filters = this.convertValues(source["filters"], DialogFilter);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ChooseSaveFileRequest {
	    defaultName: string;
	    filters: DialogFilter[];
	
	    static createFrom(source: any = {}) {
	        return new ChooseSaveFileRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.defaultName = source["defaultName"];
	        this.filters = this.convertValues(source["filters"], DialogFilter);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CodeEditorRequest {
	    editor: string;
	    terminal: string;
	    command: string;
	
	    static createFrom(source: any = {}) {
	        return new CodeEditorRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.editor = source["editor"];
	        this.terminal = source["terminal"];
	        this.command = source["command"];
	    }
	}
	export class CodeFolderRequest {
	    notebookId: string;
	    folder: string;
	
	    static createFrom(source: any = {}) {
	        return new CodeFolderRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	        this.folder = source["folder"];
	    }
	}
	export class ConfigureAgentRequest {
	    enabled: boolean;
	    books: string[];
	    allowProposals: boolean;
	    directWrite: boolean;
	    shareCustomTemplates?: boolean;
	    restoreOnLaunch?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ConfigureAgentRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.books = source["books"];
	        this.allowProposals = source["allowProposals"];
	        this.directWrite = source["directWrite"];
	        this.shareCustomTemplates = source["shareCustomTemplates"];
	        this.restoreOnLaunch = source["restoreOnLaunch"];
	    }
	}
	export class ConfigureHTTPRequest {
	    enabled: boolean;
	    port: number;
	    readOnly: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ConfigureHTTPRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.port = source["port"];
	        this.readOnly = source["readOnly"];
	    }
	}
	export class ConfigureTerminalRequest {
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ConfigureTerminalRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	    }
	}
	export class ConfirmSyncSetupRequest {
	    lastGroup: string;
	
	    static createFrom(source: any = {}) {
	        return new ConfirmSyncSetupRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lastGroup = source["lastGroup"];
	    }
	}
	export class ConnectGitHubRequest {
	    token: string;
	
	    static createFrom(source: any = {}) {
	        return new ConnectGitHubRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.token = source["token"];
	    }
	}
	export class CreateBackupRequest {
	    path: string;
	    replace: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CreateBackupRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.replace = source["replace"];
	    }
	}
	export class CreateNoteFromTemplateRequest {
	    templateId: string;
	    notebookId?: string;
	    tags: string[];
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateNoteFromTemplateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.templateId = source["templateId"];
	        this.notebookId = source["notebookId"];
	        this.tags = source["tags"];
	        this.status = source["status"];
	    }
	}
	export class CreateNoteRequest {
	    id: string;
	    notebookId?: string;
	    title: string;
	    body: string;
	    tags: string[];
	    status: string;
	    updatedAt: number;
	    pinned?: boolean;
	    sourceTemplateId?: string;
	    createdAt?: number;
	    deletedAt?: number;
	    agentUnread?: boolean;
	    published?: PublishedRequest;
	    order?: number;
	    revisions?: RevisionRequest[];
	    conflictCopy?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CreateNoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.notebookId = source["notebookId"];
	        this.title = source["title"];
	        this.body = source["body"];
	        this.tags = source["tags"];
	        this.status = source["status"];
	        this.updatedAt = source["updatedAt"];
	        this.pinned = source["pinned"];
	        this.sourceTemplateId = source["sourceTemplateId"];
	        this.createdAt = source["createdAt"];
	        this.deletedAt = source["deletedAt"];
	        this.agentUnread = source["agentUnread"];
	        this.published = this.convertValues(source["published"], PublishedRequest);
	        this.order = source["order"];
	        this.revisions = this.convertValues(source["revisions"], RevisionRequest);
	        this.conflictCopy = source["conflictCopy"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CreateNotebookFromTemplateRequest {
	    templateId: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateNotebookFromTemplateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.templateId = source["templateId"];
	    }
	}
	export class DeleteNoteRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new DeleteNoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	export class DeleteNotebookRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new DeleteNotebookRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	export class DeleteTemplateRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new DeleteTemplateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	
	export class DialogOutput {
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new DialogOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	    }
	}
	export class DisableRequest {
	    notebookId: string;
	
	    static createFrom(source: any = {}) {
	        return new DisableRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	    }
	}
	export class DuplicateNoteRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new DuplicateNoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	export class EnableRequest {
	    folder: string;
	    notebookId: string;
	    only: string[];
	
	    static createFrom(source: any = {}) {
	        return new EnableRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folder = source["folder"];
	        this.notebookId = source["notebookId"];
	        this.only = source["only"];
	    }
	}
	export class ExportMarkdownFileRequest {
	    path: string;
	    noteId: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportMarkdownFileRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.noteId = source["noteId"];
	    }
	}
	export class ExportMarkdownTreeRequest {
	    parent: string;
	    notebookId?: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportMarkdownTreeRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.parent = source["parent"];
	        this.notebookId = source["notebookId"];
	    }
	}
	export class PageRequest {
	    id: string;
	    title: string;
	    filename: string;
	    html: string;
	
	    static createFrom(source: any = {}) {
	        return new PageRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.filename = source["filename"];
	        this.html = source["html"];
	    }
	}
	export class ExportNoteHTMLRequest {
	    path: string;
	    page: PageRequest;
	    pages: PageRequest[];
	
	    static createFrom(source: any = {}) {
	        return new ExportNoteHTMLRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.page = this.convertValues(source["page"], PageRequest);
	        this.pages = this.convertValues(source["pages"], PageRequest);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ExportNotePDFRequest {
	    path: string;
	    page: PageRequest;
	    pages: PageRequest[];
	    pageSize: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportNotePDFRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.page = this.convertValues(source["page"], PageRequest);
	        this.pages = this.convertValues(source["pages"], PageRequest);
	        this.pageSize = source["pageSize"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ExportNotebookHTMLRequest {
	    folder: string;
	    pages: PageRequest[];
	
	    static createFrom(source: any = {}) {
	        return new ExportNotebookHTMLRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folder = source["folder"];
	        this.pages = this.convertValues(source["pages"], PageRequest);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GitHubSnippetRequest {
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new GitHubSnippetRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	    }
	}
	export class ImportMarkdownFileRequest {
	    path: string;
	    notebookId?: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportMarkdownFileRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.notebookId = source["notebookId"];
	    }
	}
	export class ImportMarkdownFolderRequest {
	    path: string;
	    notebookId?: string;
	    createNotebook: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ImportMarkdownFolderRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.notebookId = source["notebookId"];
	        this.createNotebook = source["createNotebook"];
	    }
	}
	export class JoinSyncRequest {
	    code: string;
	
	    static createFrom(source: any = {}) {
	        return new JoinSyncRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	    }
	}
	export class ListBacklinksRequest {
	    noteId: string;
	
	    static createFrom(source: any = {}) {
	        return new ListBacklinksRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.noteId = source["noteId"];
	    }
	}
	export class MarkNoteAgentUnreadRequest {
	    id: string;
	    unread: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MarkNoteAgentUnreadRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.unread = source["unread"];
	    }
	}
	export class MoveNoteRequest {
	    id: string;
	    notebookId?: string;
	
	    static createFrom(source: any = {}) {
	        return new MoveNoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.notebookId = source["notebookId"];
	    }
	}
	export class MoveNotebookRequest {
	    id: string;
	    parentId?: string;
	
	    static createFrom(source: any = {}) {
	        return new MoveNotebookRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.parentId = source["parentId"];
	    }
	}
	export class NoteLinkEvent {
	    link: string;
	    sequence: number;
	
	    static createFrom(source: any = {}) {
	        return new NoteLinkEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.link = source["link"];
	        this.sequence = source["sequence"];
	    }
	}
	
	export class NoteTextRequest {
	    title: string;
	    body: string;
	
	    static createFrom(source: any = {}) {
	        return new NoteTextRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.body = source["body"];
	    }
	}
	export class OpenCodeRequest {
	    notebookId: string;
	    path: string;
	    line: number;
	
	    static createFrom(source: any = {}) {
	        return new OpenCodeRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	        this.path = source["path"];
	        this.line = source["line"];
	    }
	}
	export class OutlineMarkdownRequest {
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new OutlineMarkdownRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	    }
	}
	
	export class PageTitleRequest {
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new PageTitleRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	    }
	}
	export class PublishNoteRequest {
	    noteId: string;
	    html: string;
	
	    static createFrom(source: any = {}) {
	        return new PublishNoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.noteId = source["noteId"];
	        this.html = source["html"];
	    }
	}
	
	export class ReadBackupRequest {
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new ReadBackupRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	    }
	}
	export class RecreateFileRequest {
	    notebookId: string;
	    noteId: string;
	
	    static createFrom(source: any = {}) {
	        return new RecreateFileRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	        this.noteId = source["noteId"];
	    }
	}
	export class RegisterShortcutsRequest {
	    showHide: string;
	    quickNote: string;
	
	    static createFrom(source: any = {}) {
	        return new RegisterShortcutsRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.showHide = source["showHide"];
	        this.quickNote = source["quickNote"];
	    }
	}
	export class RejectProposalRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new RejectProposalRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	export class RelinkRequest {
	    notebookId: string;
	    folder: string;
	
	    static createFrom(source: any = {}) {
	        return new RelinkRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	        this.folder = source["folder"];
	    }
	}
	export class RemoveAIProviderRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new RemoveAIProviderRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	export class RenameNotebookRequest {
	    id: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new RenameNotebookRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}
	export class RenderMarkdownRequest {
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new RenderMarkdownRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	    }
	}
	export class RenderNoteRequest {
	    noteId: string;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new RenderNoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.noteId = source["noteId"];
	        this.source = source["source"];
	    }
	}
	export class RenderPageHTMLRequest {
	    page: PageRequest;
	    pages: PageRequest[];
	
	    static createFrom(source: any = {}) {
	        return new RenderPageHTMLRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page = this.convertValues(source["page"], PageRequest);
	        this.pages = this.convertValues(source["pages"], PageRequest);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ReorderNotebookRequest {
	    id: string;
	    parentId?: string;
	    beforeId?: string;
	    afterId?: string;
	
	    static createFrom(source: any = {}) {
	        return new ReorderNotebookRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.parentId = source["parentId"];
	        this.beforeId = source["beforeId"];
	        this.afterId = source["afterId"];
	    }
	}
	export class ReorderNotesRequest {
	    ids: string[];
	
	    static createFrom(source: any = {}) {
	        return new ReorderNotesRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ids = source["ids"];
	    }
	}
	export class RestoreBackupRequest {
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new RestoreBackupRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	    }
	}
	export class RestoreNoteRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new RestoreNoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	export class RestoreRevisionRequest {
	    id: string;
	    index: number;
	
	    static createFrom(source: any = {}) {
	        return new RestoreRevisionRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.index = source["index"];
	    }
	}
	
	export class ReviewProposalRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new ReviewProposalRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	
	export class RewriteRequest {
	    provider: string;
	    instruction: string;
	    selection: string;
	
	    static createFrom(source: any = {}) {
	        return new RewriteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.instruction = source["instruction"];
	        this.selection = source["selection"];
	    }
	}
	export class SaveAIProviderRequest {
	    provider: string;
	    name: string;
	    url: string;
	    auth: string;
	    model: string;
	    fastModel: string;
	    key: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveAIProviderRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.auth = source["auth"];
	        this.model = source["model"];
	        this.fastModel = source["fastModel"];
	        this.key = source["key"];
	    }
	}
	export class SaveAttachmentRequest {
	    uri: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveAttachmentRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uri = source["uri"];
	        this.name = source["name"];
	    }
	}
	export class SaveNoteEditRequest {
	    id: string;
	    base: NoteTextRequest;
	    edit: NoteTextRequest;
	
	    static createFrom(source: any = {}) {
	        return new SaveNoteEditRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.base = this.convertValues(source["base"], NoteTextRequest);
	        this.edit = this.convertValues(source["edit"], NoteTextRequest);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SaveTemplateRequest {
	    id: string;
	    title: string;
	    body: string;
	    category?: string;
	    status?: string;
	    meta?: Record<string, any>;
	    agentInstructions?: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveTemplateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.body = source["body"];
	        this.category = source["category"];
	        this.status = source["status"];
	        this.meta = source["meta"];
	        this.agentInstructions = source["agentInstructions"];
	    }
	}
	export class SearchNotesRequest {
	    notebookId?: string;
	    search: string;
	    tag: string;
	    status: string;
	    pinnedOnly: boolean;
	    order: string;
	
	    static createFrom(source: any = {}) {
	        return new SearchNotesRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	        this.search = source["search"];
	        this.tag = source["tag"];
	        this.status = source["status"];
	        this.pinnedOnly = source["pinnedOnly"];
	        this.order = source["order"];
	    }
	}
	export class SetCaptureNotebookRequest {
	    notebookId?: string;
	
	    static createFrom(source: any = {}) {
	        return new SetCaptureNotebookRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	    }
	}
	export class SetConnectionSoundRequest {
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SetConnectionSoundRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	    }
	}
	export class SetDragTextRequest {
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new SetDragTextRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	    }
	}
	export class SetLinkedContextRequest {
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SetLinkedContextRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	    }
	}
	export class SetNotePinnedRequest {
	    id: string;
	    pinned: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SetNotePinnedRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.pinned = source["pinned"];
	    }
	}
	export class SetNoteStatusRequest {
	    id: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new SetNoteStatusRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.status = source["status"];
	    }
	}
	export class SetNoteTagsRequest {
	    id: string;
	    tags: string[];
	
	    static createFrom(source: any = {}) {
	        return new SetNoteTagsRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.tags = source["tags"];
	    }
	}
	export class SetNotebookIconRequest {
	    id: string;
	    icon?: string;
	
	    static createFrom(source: any = {}) {
	        return new SetNotebookIconRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.icon = source["icon"];
	    }
	}
	export class SetProposalSoundRequest {
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SetProposalSoundRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	    }
	}
	export class SetSuggestionsRequest {
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SetSuggestionsRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	    }
	}
	export class SkipNoteRequest {
	    notebookId: string;
	    noteId: string;
	
	    static createFrom(source: any = {}) {
	        return new SkipNoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	        this.noteId = source["noteId"];
	    }
	}
	export class SuggestFolderRequest {
	    notebookId: string;
	
	    static createFrom(source: any = {}) {
	        return new SuggestFolderRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notebookId = source["notebookId"];
	    }
	}
	export class SuggestRequest {
	    id?: string;
	    title?: string;
	    heading?: string;
	    before: string;
	    after: string;
	    noteId?: string;
	    links?: string[];
	
	    static createFrom(source: any = {}) {
	        return new SuggestRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.heading = source["heading"];
	        this.before = source["before"];
	        this.after = source["after"];
	        this.noteId = source["noteId"];
	        this.links = source["links"];
	    }
	}
	export class SyncCaptureRequest {
	    title: string;
	    body: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncCaptureRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.body = source["body"];
	    }
	}
	export class TestAIProviderRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new TestAIProviderRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	export class TrashNoteRequest {
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new TrashNoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	    }
	}
	export class UnpublishNoteRequest {
	    noteId: string;
	
	    static createFrom(source: any = {}) {
	        return new UnpublishNoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.noteId = source["noteId"];
	    }
	}
	export class UpdateNoteBodyRequest {
	    id: string;
	    body: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateNoteBodyRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.body = source["body"];
	    }
	}
	export class UpdateNoteRequest {
	    id: string;
	    title: string;
	    body: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateNoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.body = source["body"];
	    }
	}
	export class UpdateOnboardingRequest {
	    hidden?: boolean;
	    complete: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateOnboardingRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hidden = source["hidden"];
	        this.complete = source["complete"];
	    }
	}
	export class UpdateUIStateRequest {
	    patch: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new UpdateUIStateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.patch = source["patch"];
	    }
	}
	export class UpdateWorkspaceSettingsRequest {
	    patch: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new UpdateWorkspaceSettingsRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.patch = source["patch"];
	    }
	}

}

export namespace webpage {
	
	export class SnippetOutputData {
	    code: string;
	    fence: string;
	    filename: string;
	    firstLine: number;
	
	    static createFrom(source: any = {}) {
	        return new SnippetOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.fence = source["fence"];
	        this.filename = source["filename"];
	        this.firstLine = source["firstLine"];
	    }
	}
	export class GetGitHubSnippetOutput {
	    data: SnippetOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetGitHubSnippetOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], SnippetOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PageTitleOutputData {
	    title: string;
	
	    static createFrom(source: any = {}) {
	        return new PageTitleOutputData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	    }
	}
	export class GetPageTitleOutput {
	    data: PageTitleOutputData;
	
	    static createFrom(source: any = {}) {
	        return new GetPageTitleOutput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], PageTitleOutputData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	

}


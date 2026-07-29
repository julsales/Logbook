export namespace notes {
	
	export class Note {
	    ID: number;
	    Title: string;
	    BodyMarkdown: string;
	    Source: string;
	    SourcePath: string;
	    ContentHash: string;
	    FileStatus: string;
	    LastReconciledAt: string;
	    CreatedAt: string;
	    UpdatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Note(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Title = source["Title"];
	        this.BodyMarkdown = source["BodyMarkdown"];
	        this.Source = source["Source"];
	        this.SourcePath = source["SourcePath"];
	        this.ContentHash = source["ContentHash"];
	        this.FileStatus = source["FileStatus"];
	        this.LastReconciledAt = source["LastReconciledAt"];
	        this.CreatedAt = source["CreatedAt"];
	        this.UpdatedAt = source["UpdatedAt"];
	    }
	}
	export class OrphanMarkdown {
	    RelativePath: string;
	    DisplayLabel: string;
	
	    static createFrom(source: any = {}) {
	        return new OrphanMarkdown(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.RelativePath = source["RelativePath"];
	        this.DisplayLabel = source["DisplayLabel"];
	    }
	}
	export class ReconcileResult {
	    Reconciled: number;
	    Missing: number;
	
	    static createFrom(source: any = {}) {
	        return new ReconcileResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Reconciled = source["Reconciled"];
	        this.Missing = source["Missing"];
	    }
	}
	export class RecoverySnapshot {
	    ID: string;
	    NoteID: number;
	    BodyMarkdown: string;
	    CreatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new RecoverySnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.NoteID = source["NoteID"];
	        this.BodyMarkdown = source["BodyMarkdown"];
	        this.CreatedAt = source["CreatedAt"];
	    }
	}
	export class SaveRequest {
	    ID: number;
	    Title: string;
	    BodyMarkdown: string;
	    ExpectedContentHash: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Title = source["Title"];
	        this.BodyMarkdown = source["BodyMarkdown"];
	        this.ExpectedContentHash = source["ExpectedContentHash"];
	    }
	}
	export class SaveResult {
	    Note: Note;
	    Outcome: string;
	    RecoverySnapshot: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Note = this.convertValues(source["Note"], Note);
	        this.Outcome = source["Outcome"];
	        this.RecoverySnapshot = source["RecoverySnapshot"];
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
	export class Summary {
	    ID: number;
	    Title: string;
	    Preview: string;
	    UpdatedAt: string;
	    Source: string;
	    SourcePath: string;
	    ContentHash: string;
	    FileStatus: string;
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Title = source["Title"];
	        this.Preview = source["Preview"];
	        this.UpdatedAt = source["UpdatedAt"];
	        this.Source = source["Source"];
	        this.SourcePath = source["SourcePath"];
	        this.ContentHash = source["ContentHash"];
	        this.FileStatus = source["FileStatus"];
	    }
	}

}

export namespace tags {
	
	export class Tag {
	    ID: number;
	    Name: string;
	    CreatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Tag(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.CreatedAt = source["CreatedAt"];
	    }
	}

}

export namespace workspace {
	
	export class WorkspaceMetadata {
	    Name: string;
	    Path: string;
	    FilesPath: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceMetadata(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Name = source["Name"];
	        this.Path = source["Path"];
	        this.FilesPath = source["FilesPath"];
	    }
	}

}


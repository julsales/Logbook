export namespace notes {
	
	export class Note {
	    ID: number;
	    Title: string;
	    BodyMarkdown: string;
	    Source: string;
	    SourcePath: string;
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
	        this.CreatedAt = source["CreatedAt"];
	        this.UpdatedAt = source["UpdatedAt"];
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
	export class Summary {
	    ID: number;
	    Title: string;
	    Preview: string;
	    UpdatedAt: string;
	    Source: string;
	    SourcePath: string;
	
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


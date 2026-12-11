export namespace ai {
	
	export class ChatModelChoice {
	    id: string;
	    languageFit: string;
	    languageSupported: boolean;
	    compatible: boolean;
	    recommended: boolean;
	    installed: boolean;
	    summary: string;
	    weightGB: number;
	    needsGB: number;
	    budgetGB: number;
	    budgetSource: string;
	
	    static createFrom(source: any = {}) {
	        return new ChatModelChoice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.languageFit = source["languageFit"];
	        this.languageSupported = source["languageSupported"];
	        this.compatible = source["compatible"];
	        this.recommended = source["recommended"];
	        this.installed = source["installed"];
	        this.summary = source["summary"];
	        this.weightGB = source["weightGB"];
	        this.needsGB = source["needsGB"];
	        this.budgetGB = source["budgetGB"];
	        this.budgetSource = source["budgetSource"];
	    }
	}
	export class ContextSettings {
	    selected: number;
	    resolved: number;
	    model: string;
	    options: number[];
	
	    static createFrom(source: any = {}) {
	        return new ContextSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.selected = source["selected"];
	        this.resolved = source["resolved"];
	        this.model = source["model"];
	        this.options = source["options"];
	    }
	}
	export class DownloadableModel {
	    id: string;
	    languageFit: string;
	    languageSupported: boolean;
	    installed: boolean;
	    compatible: boolean;
	    recommended: boolean;
	    embed: boolean;
	    weightGB: number;
	    summary: string;
	    needsGB: number;
	    budgetGB: number;
	    budgetSource: string;
	
	    static createFrom(source: any = {}) {
	        return new DownloadableModel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.languageFit = source["languageFit"];
	        this.languageSupported = source["languageSupported"];
	        this.installed = source["installed"];
	        this.compatible = source["compatible"];
	        this.recommended = source["recommended"];
	        this.embed = source["embed"];
	        this.weightGB = source["weightGB"];
	        this.summary = source["summary"];
	        this.needsGB = source["needsGB"];
	        this.budgetGB = source["budgetGB"];
	        this.budgetSource = source["budgetSource"];
	    }
	}
	export class LanguageOption {
	    code: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new LanguageOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	    }
	}
	export class LanguageSettings {
	    selected: string;
	    resolved: string;
	    options: LanguageOption[];
	
	    static createFrom(source: any = {}) {
	        return new LanguageSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.selected = source["selected"];
	        this.resolved = source["resolved"];
	        this.options = this.convertValues(source["options"], LanguageOption);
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
	export class OllamaVersionStatus {
	    checked: boolean;
	    version: string;
	    minimum: string;
	    outdated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OllamaVersionStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.checked = source["checked"];
	        this.version = source["version"];
	        this.minimum = source["minimum"];
	        this.outdated = source["outdated"];
	    }
	}

}

export namespace app {
	
	export class FolderImportOutcome {
	    status: string;
	    name: string;
	    imported: number;
	    total: number;
	    notebooks: string[];
	    looseNotes: number;
	    skipped: ingest.SkippedFile[];
	    skippedCount: number;
	
	    static createFrom(source: any = {}) {
	        return new FolderImportOutcome(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.name = source["name"];
	        this.imported = source["imported"];
	        this.total = source["total"];
	        this.notebooks = source["notebooks"];
	        this.looseNotes = source["looseNotes"];
	        this.skipped = this.convertValues(source["skipped"], ingest.SkippedFile);
	        this.skippedCount = source["skippedCount"];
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

export namespace chat {
	
	export class Message {
	    id: number;
	    threadId: number;
	    role: string;
	    mode: string;
	    body: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.threadId = source["threadId"];
	        this.role = source["role"];
	        this.mode = source["mode"];
	        this.body = source["body"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class Proposal {
	    id: number;
	    noteId: number;
	    kind: string;
	    markdown: string;
	    quiz?: quizzes.StartResult;
	
	    static createFrom(source: any = {}) {
	        return new Proposal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.noteId = source["noteId"];
	        this.kind = source["kind"];
	        this.markdown = source["markdown"];
	        this.quiz = this.convertValues(source["quiz"], quizzes.StartResult);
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

export namespace enemstudy {
	
	export class DerivedQuestion {
	    id: number;
	    noteId: number;
	    baseQuestionId: string;
	    area: string;
	    model: string;
	    question: string;
	    answer: string;
	    pInvalid?: number;
	    filterDecision: string;
	    filterModel?: string;
	    flashcardId?: number;
	    synthetic: boolean;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new DerivedQuestion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.noteId = source["noteId"];
	        this.baseQuestionId = source["baseQuestionId"];
	        this.area = source["area"];
	        this.model = source["model"];
	        this.question = source["question"];
	        this.answer = source["answer"];
	        this.pInvalid = source["pInvalid"];
	        this.filterDecision = source["filterDecision"];
	        this.filterModel = source["filterModel"];
	        this.flashcardId = source["flashcardId"];
	        this.synthetic = source["synthetic"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class JudgeStatus {
	    required: boolean;
	    model: string;
	    installed: boolean;
	    sizeGb: number;
	    unchecked?: boolean;
	    belowMinimum?: boolean;
	    tooLarge?: string;
	    memoryGb?: number;
	
	    static createFrom(source: any = {}) {
	        return new JudgeStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.required = source["required"];
	        this.model = source["model"];
	        this.installed = source["installed"];
	        this.sizeGb = source["sizeGb"];
	        this.unchecked = source["unchecked"];
	        this.belowMinimum = source["belowMinimum"];
	        this.tooLarge = source["tooLarge"];
	        this.memoryGb = source["memoryGb"];
	    }
	}
	export class Status {
	    published: boolean;
	    installed: boolean;
	    questions: number;
	    classifier: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.published = source["published"];
	        this.installed = source["installed"];
	        this.questions = source["questions"];
	        this.classifier = source["classifier"];
	    }
	}

}

export namespace flashcards {
	
	export class Flashcard {
	    id: number;
	    note_id: number;
	    front: string;
	    back: string;
	    sort_order: number;
	    created_at: string;
	    updated_at: string;
	    review_item_id?: number;
	    enem_area?: string;
	    enem_base_question_id?: string;
	
	    static createFrom(source: any = {}) {
	        return new Flashcard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.note_id = source["note_id"];
	        this.front = source["front"];
	        this.back = source["back"];
	        this.sort_order = source["sort_order"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	        this.review_item_id = source["review_item_id"];
	        this.enem_area = source["enem_area"];
	        this.enem_base_question_id = source["enem_base_question_id"];
	    }
	}

}

export namespace generalchat {
	
	export class Citation {
	    sourceKind: string;
	    sourceId: number;
	    chunkId: number;
	    title: string;
	
	    static createFrom(source: any = {}) {
	        return new Citation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourceKind = source["sourceKind"];
	        this.sourceId = source["sourceId"];
	        this.chunkId = source["chunkId"];
	        this.title = source["title"];
	    }
	}
	export class Conversation {
	    id: number;
	    title: string;
	    createdAt: string;
	    updatedAt: string;
	    messageCount: number;
	    current: boolean;
	    snippet: string;
	
	    static createFrom(source: any = {}) {
	        return new Conversation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.messageCount = source["messageCount"];
	        this.current = source["current"];
	        this.snippet = source["snippet"];
	    }
	}
	export class Message {
	    id: number;
	    threadId: number;
	    role: string;
	    mode: string;
	    body: string;
	    createdAt: string;
	    citations?: Citation[];
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.threadId = source["threadId"];
	        this.role = source["role"];
	        this.mode = source["mode"];
	        this.body = source["body"];
	        this.createdAt = source["createdAt"];
	        this.citations = this.convertValues(source["citations"], Citation);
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

export namespace ingest {
	
	export class PlannedNotebook {
	    folder: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new PlannedNotebook(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folder = source["folder"];
	        this.name = source["name"];
	    }
	}
	export class DirectoryPlan {
	    name: string;
	    notes: number;
	    folders: number;
	    looseNotes: number;
	    single: PlannedNotebook;
	    perFolder: PlannedNotebook[];
	
	    static createFrom(source: any = {}) {
	        return new DirectoryPlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.notes = source["notes"];
	        this.folders = source["folders"];
	        this.looseNotes = source["looseNotes"];
	        this.single = this.convertValues(source["single"], PlannedNotebook);
	        this.perFolder = this.convertValues(source["perFolder"], PlannedNotebook);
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
	export class PDFInfo {
	    pages: number;
	    pagesWithText: number;
	
	    static createFrom(source: any = {}) {
	        return new PDFInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pages = source["pages"];
	        this.pagesWithText = source["pagesWithText"];
	    }
	}
	
	export class SkippedFile {
	    path: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new SkippedFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.reason = source["reason"];
	    }
	}

}

export namespace main {
	
	export class MachineSummary {
	    ramGB: number;
	    vramGB: number;
	
	    static createFrom(source: any = {}) {
	        return new MachineSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ramGB = source["ramGB"];
	        this.vramGB = source["vramGB"];
	    }
	}
	export class NotebookExport {
	    folder: string;
	    notes: number;
	
	    static createFrom(source: any = {}) {
	        return new NotebookExport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folder = source["folder"];
	        this.notes = source["notes"];
	    }
	}
	export class RAGStatus {
	    IndexedNotes: number;
	    PendingSources: number;
	    Sync: rag.SyncState;
	
	    static createFrom(source: any = {}) {
	        return new RAGStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.IndexedNotes = source["IndexedNotes"];
	        this.PendingSources = source["PendingSources"];
	        this.Sync = this.convertValues(source["Sync"], rag.SyncState);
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

export namespace notebooks {
	
	export class NoteMove {
	    noteId: number;
	    fromNotebook: string;
	    fromSection: string;
	    toNotebook: string;
	    toSection: string;
	
	    static createFrom(source: any = {}) {
	        return new NoteMove(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.noteId = source["noteId"];
	        this.fromNotebook = source["fromNotebook"];
	        this.fromSection = source["fromSection"];
	        this.toNotebook = source["toNotebook"];
	        this.toSection = source["toSection"];
	    }
	}
	export class MoveBatch {
	    moves: NoteMove[];
	
	    static createFrom(source: any = {}) {
	        return new MoveBatch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.moves = this.convertValues(source["moves"], NoteMove);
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
	
	export class Section {
	    name: string;
	    noteIds: number[];
	
	    static createFrom(source: any = {}) {
	        return new Section(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.noteIds = source["noteIds"];
	    }
	}
	export class Notebook {
	    name: string;
	    color: string;
	    favorite: boolean;
	    favoritedAt: string;
	    loose: boolean;
	    outOfReview: boolean;
	    noteCount: number;
	    noteIds: number[];
	    sections: Section[];
	
	    static createFrom(source: any = {}) {
	        return new Notebook(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.color = source["color"];
	        this.favorite = source["favorite"];
	        this.favoritedAt = source["favoritedAt"];
	        this.loose = source["loose"];
	        this.outOfReview = source["outOfReview"];
	        this.noteCount = source["noteCount"];
	        this.noteIds = source["noteIds"];
	        this.sections = this.convertValues(source["sections"], Section);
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

export namespace preferences {
	
	export class Preferences {
	    setupCompleted: boolean;
	    theme: string;
	    language: string;
	    textSize: string;
	
	    static createFrom(source: any = {}) {
	        return new Preferences(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.setupCompleted = source["setupCompleted"];
	        this.theme = source["theme"];
	        this.language = source["language"];
	        this.textSize = source["textSize"];
	    }
	}

}

export namespace quizgen {
	
	export class Request {
	    noteId: number;
	    modelId: string;
	    kind: string;
	    multipleChoice: number;
	    typed: number;
	    selection?: string;
	
	    static createFrom(source: any = {}) {
	        return new Request(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.noteId = source["noteId"];
	        this.modelId = source["modelId"];
	        this.kind = source["kind"];
	        this.multipleChoice = source["multipleChoice"];
	        this.typed = source["typed"];
	        this.selection = source["selection"];
	    }
	}
	export class Status {
	    enemAvailable: boolean;
	    enemMessage?: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enemAvailable = source["enemAvailable"];
	        this.enemMessage = source["enemMessage"];
	    }
	}

}

export namespace quizzes {
	
	export class Alternative {
	    text: string;
	    correct: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Alternative(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.correct = source["correct"];
	    }
	}
	export class Question {
	    id: number;
	    attemptId: number;
	    itemId?: number;
	    type: string;
	    prompt: string;
	    alternatives: Alternative[];
	    answer: string;
	    explanation?: string;
	    userAnswer?: string;
	    chosenIndex: number;
	    correct: boolean;
	    sortOrder: number;
	    area?: string;
	    origin?: string;
	
	    static createFrom(source: any = {}) {
	        return new Question(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.attemptId = source["attemptId"];
	        this.itemId = source["itemId"];
	        this.type = source["type"];
	        this.prompt = source["prompt"];
	        this.alternatives = this.convertValues(source["alternatives"], Alternative);
	        this.answer = source["answer"];
	        this.explanation = source["explanation"];
	        this.userAnswer = source["userAnswer"];
	        this.chosenIndex = source["chosenIndex"];
	        this.correct = source["correct"];
	        this.sortOrder = source["sortOrder"];
	        this.area = source["area"];
	        this.origin = source["origin"];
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
	export class Attempt {
	    id: number;
	    quizId: number;
	    noteId: number;
	    score: number;
	    total: number;
	    completedAt: string;
	    questions?: Question[];
	
	    static createFrom(source: any = {}) {
	        return new Attempt(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.quizId = source["quizId"];
	        this.noteId = source["noteId"];
	        this.score = source["score"];
	        this.total = source["total"];
	        this.completedAt = source["completedAt"];
	        this.questions = this.convertValues(source["questions"], Question);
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
	export class QuestionView {
	    id: number;
	    attemptId: number;
	    type: string;
	    prompt: string;
	    alternatives: string[];
	    sortOrder: number;
	    area?: string;
	    origin?: string;
	
	    static createFrom(source: any = {}) {
	        return new QuestionView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.attemptId = source["attemptId"];
	        this.type = source["type"];
	        this.prompt = source["prompt"];
	        this.alternatives = source["alternatives"];
	        this.sortOrder = source["sortOrder"];
	        this.area = source["area"];
	        this.origin = source["origin"];
	    }
	}
	export class AttemptView {
	    attempt: Attempt;
	    questions: QuestionView[];
	
	    static createFrom(source: any = {}) {
	        return new AttemptView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.attempt = this.convertValues(source["attempt"], Attempt);
	        this.questions = this.convertValues(source["questions"], QuestionView);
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
	export class PreviewItem {
	    id: number;
	    type: string;
	    prompt: string;
	    alternatives: string[];
	    area?: string;
	    origin?: string;
	
	    static createFrom(source: any = {}) {
	        return new PreviewItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.prompt = source["prompt"];
	        this.alternatives = source["alternatives"];
	        this.area = source["area"];
	        this.origin = source["origin"];
	    }
	}
	export class DraftPreview {
	    quizId: number;
	    noteId: number;
	    title: string;
	    kind: string;
	    items: PreviewItem[];
	
	    static createFrom(source: any = {}) {
	        return new DraftPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.quizId = source["quizId"];
	        this.noteId = source["noteId"];
	        this.title = source["title"];
	        this.kind = source["kind"];
	        this.items = this.convertValues(source["items"], PreviewItem);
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
	export class Item {
	    id: number;
	    quizId: number;
	    type: string;
	    prompt: string;
	    alternatives: Alternative[];
	    answer: string;
	    explanation: string;
	    area?: string;
	    origin?: string;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.quizId = source["quizId"];
	        this.type = source["type"];
	        this.prompt = source["prompt"];
	        this.alternatives = this.convertValues(source["alternatives"], Alternative);
	        this.answer = source["answer"];
	        this.explanation = source["explanation"];
	        this.area = source["area"];
	        this.origin = source["origin"];
	        this.sortOrder = source["sortOrder"];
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
	export class ItemInput {
	    type: string;
	    prompt: string;
	    alternatives: Alternative[];
	    answer: string;
	    explanation: string;
	    area?: string;
	    origin?: string;
	
	    static createFrom(source: any = {}) {
	        return new ItemInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.prompt = source["prompt"];
	        this.alternatives = this.convertValues(source["alternatives"], Alternative);
	        this.answer = source["answer"];
	        this.explanation = source["explanation"];
	        this.area = source["area"];
	        this.origin = source["origin"];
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
	
	
	
	export class Quiz {
	    id: number;
	    noteId: number;
	    title: string;
	    kind: string;
	    createdAt: string;
	    updatedAt: string;
	    items: Item[];
	
	    static createFrom(source: any = {}) {
	        return new Quiz(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.noteId = source["noteId"];
	        this.title = source["title"];
	        this.kind = source["kind"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.items = this.convertValues(source["items"], Item);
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
	export class QuizSummary {
	    id: number;
	    noteId: number;
	    title: string;
	    kind: string;
	    createdAt: string;
	    updatedAt: string;
	    itemCount: number;
	    multipleChoiceCount: number;
	    typedCount: number;
	    attemptCount: number;
	    lastScore: number;
	    lastTotal: number;
	    lastCompletedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new QuizSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.noteId = source["noteId"];
	        this.title = source["title"];
	        this.kind = source["kind"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.itemCount = source["itemCount"];
	        this.multipleChoiceCount = source["multipleChoiceCount"];
	        this.typedCount = source["typedCount"];
	        this.attemptCount = source["attemptCount"];
	        this.lastScore = source["lastScore"];
	        this.lastTotal = source["lastTotal"];
	        this.lastCompletedAt = source["lastCompletedAt"];
	    }
	}
	export class StartResult {
	    attempt: Attempt;
	    questions: Question[];
	
	    static createFrom(source: any = {}) {
	        return new StartResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.attempt = this.convertValues(source["attempt"], Attempt);
	        this.questions = this.convertValues(source["questions"], Question);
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

export namespace rag {
	
	export class SyncState {
	    Status: string;
	    Done: number;
	    Total: number;
	    Message: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Status = source["Status"];
	        this.Done = source["Done"];
	        this.Total = source["Total"];
	        this.Message = source["Message"];
	    }
	}

}

export namespace review {
	
	export class DueCard {
	    reviewItemId: number;
	    flashcardId: number;
	    noteId: number;
	    front: string;
	    back: string;
	    dueAt: string;
	    state: string;
	
	    static createFrom(source: any = {}) {
	        return new DueCard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.reviewItemId = source["reviewItemId"];
	        this.flashcardId = source["flashcardId"];
	        this.noteId = source["noteId"];
	        this.front = source["front"];
	        this.back = source["back"];
	        this.dueAt = source["dueAt"];
	        this.state = source["state"];
	    }
	}
	export class HistoryEntry {
	    id: number;
	    reviewItemId: number;
	    flashcardId: number;
	    front: string;
	    result: string;
	    reviewedAt: string;
	    area?: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.reviewItemId = source["reviewItemId"];
	        this.flashcardId = source["flashcardId"];
	        this.front = source["front"];
	        this.result = source["result"];
	        this.reviewedAt = source["reviewedAt"];
	        this.area = source["area"];
	    }
	}
	export class NoteChoice {
	    inReview: boolean;
	    notebookInReview: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NoteChoice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.inReview = source["inReview"];
	        this.notebookInReview = source["notebookInReview"];
	    }
	}
	export class RatingPreview {
	    rating: string;
	    dueAt: string;
	
	    static createFrom(source: any = {}) {
	        return new RatingPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rating = source["rating"];
	        this.dueAt = source["dueAt"];
	    }
	}

}

export namespace socratic {
	
	export class Status {
	    id: string;
	    published: boolean;
	    installed: boolean;
	    weightGB: number;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.published = source["published"];
	        this.installed = source["installed"];
	        this.weightGB = source["weightGB"];
	    }
	}

}

export namespace sourcedocs {
	
	export class Document {
	    id: number;
	    title: string;
	    relPath: string;
	    contentHash: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Document(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.relPath = source["relPath"];
	        this.contentHash = source["contentHash"];
	        this.createdAt = source["createdAt"];
	    }
	}

}

export namespace steer {
	
	export class Pending {
	    jobId: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Pending(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.jobId = source["jobId"];
	        this.message = source["message"];
	    }
	}

}

export namespace studyactions {
	
	export class Artifact {
	    ID: number;
	    NoteID: number;
	    Kind: string;
	    Markdown: string;
	    SourceHash: string;
	    CreatedAt: string;
	    UpdatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Artifact(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.NoteID = source["NoteID"];
	        this.Kind = source["Kind"];
	        this.Markdown = source["Markdown"];
	        this.SourceHash = source["SourceHash"];
	        this.CreatedAt = source["CreatedAt"];
	        this.UpdatedAt = source["UpdatedAt"];
	    }
	}

}

export namespace studymetrics {
	
	export class Day {
	    date: string;
	    reviews: number;
	
	    static createFrom(source: any = {}) {
	        return new Day(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.reviews = source["reviews"];
	    }
	}
	export class Report {
	    cards: number;
	    reviewedCards: number;
	    reviews: number;
	    retention: number;
	    meanRetrievability: number;
	    quizzesDone: number;
	    quizAnswered: number;
	    quizCorrect: number;
	    quizAccuracy: number;
	    studyDays: number;
	    streakDays: number;
	    activity: Day[];
	
	    static createFrom(source: any = {}) {
	        return new Report(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cards = source["cards"];
	        this.reviewedCards = source["reviewedCards"];
	        this.reviews = source["reviews"];
	        this.retention = source["retention"];
	        this.meanRetrievability = source["meanRetrievability"];
	        this.quizzesDone = source["quizzesDone"];
	        this.quizAnswered = source["quizAnswered"];
	        this.quizCorrect = source["quizCorrect"];
	        this.quizAccuracy = source["quizAccuracy"];
	        this.studyDays = source["studyDays"];
	        this.streakDays = source["streakDays"];
	        this.activity = this.convertValues(source["activity"], Day);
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

export namespace studystats {
	
	export class AreaIndicator {
	    area: string;
	    cards: number;
	    reviews: number;
	    retention: number;
	    meanRetrievability: number;
	    quizAnswered: number;
	    quizCorrect: number;
	    quizAccuracy: number;
	
	    static createFrom(source: any = {}) {
	        return new AreaIndicator(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.area = source["area"];
	        this.cards = source["cards"];
	        this.reviews = source["reviews"];
	        this.retention = source["retention"];
	        this.meanRetrievability = source["meanRetrievability"];
	        this.quizAnswered = source["quizAnswered"];
	        this.quizCorrect = source["quizCorrect"];
	        this.quizAccuracy = source["quizAccuracy"];
	    }
	}
	export class FSRSEvaluation {
	    reviews: number;
	    logLoss: number;
	    constantLogLoss: number;
	    real: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FSRSEvaluation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.reviews = source["reviews"];
	        this.logLoss = source["logLoss"];
	        this.constantLogLoss = source["constantLogLoss"];
	        this.real = source["real"];
	    }
	}
	export class Report {
	    areas: AreaIndicator[];
	    fsrs: FSRSEvaluation;
	    real: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Report(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.areas = this.convertValues(source["areas"], AreaIndicator);
	        this.fsrs = this.convertValues(source["fsrs"], FSRSEvaluation);
	        this.real = source["real"];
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

export namespace summaries {
	
	export class Summary {
	    ID: number;
	    NoteID: number;
	    Scope: string;
	    Markdown: string;
	    SourceHash: string;
	    CreatedAt: string;
	    UpdatedAt: string;
	    Stale: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.NoteID = source["NoteID"];
	        this.Scope = source["Scope"];
	        this.Markdown = source["Markdown"];
	        this.SourceHash = source["SourceHash"];
	        this.CreatedAt = source["CreatedAt"];
	        this.UpdatedAt = source["UpdatedAt"];
	        this.Stale = source["Stale"];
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

export namespace trash {
	
	export class Item {
	    id: number;
	    kind: string;
	    name: string;
	    notebook: string;
	    section: string;
	    color: string;
	    noteCount: number;
	    noteIds: number[];
	    trashedAt: string;
	    purgeAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.notebook = source["notebook"];
	        this.section = source["section"];
	        this.color = source["color"];
	        this.noteCount = source["noteCount"];
	        this.noteIds = source["noteIds"];
	        this.trashedAt = source["trashedAt"];
	        this.purgeAt = source["purgeAt"];
	    }
	}
	export class Batch {
	    items: Item[];
	
	    static createFrom(source: any = {}) {
	        return new Batch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], Item);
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
	
	export class Restored {
	    itemId: number;
	    kind: string;
	    name: string;
	    notebook: string;
	    section: string;
	    noteIds: number[];
	    renamed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Restored(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.itemId = source["itemId"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.notebook = source["notebook"];
	        this.section = source["section"];
	        this.noteIds = source["noteIds"];
	        this.renamed = source["renamed"];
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


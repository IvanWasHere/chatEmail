export namespace api {
	
	export class AppInfo {
	    version: string;
	    dataDir: string;
	    messages: number;
	    platform: string;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.dataDir = source["dataDir"];
	        this.messages = source["messages"];
	        this.platform = source["platform"];
	    }
	}
	export class NotificationSettings {
	    enabled: boolean;
	    dnd: boolean;
	    dndScheduled: boolean;
	    dndStart: string;
	    dndEnd: string;
	    dndUntil: number;
	    perAccount: Record<string, boolean>;
	
	    static createFrom(source: any = {}) {
	        return new NotificationSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.dnd = source["dnd"];
	        this.dndScheduled = source["dndScheduled"];
	        this.dndStart = source["dndStart"];
	        this.dndEnd = source["dndEnd"];
	        this.dndUntil = source["dndUntil"];
	        this.perAccount = source["perAccount"];
	    }
	}
	export class Preset {
	    imapServer: string;
	    imapPort: number;
	    smtpServer: string;
	    smtpPort: number;
	    oauthReady: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Preset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.imapServer = source["imapServer"];
	        this.imapPort = source["imapPort"];
	        this.smtpServer = source["smtpServer"];
	        this.smtpPort = source["smtpPort"];
	        this.oauthReady = source["oauthReady"];
	    }
	}

}

export namespace core {
	
	export class AccountStatus {
	    accountId: string;
	    state: string;
	    message: string;
	    fetched: number;
	    total: number;
	    at: number;
	
	    static createFrom(source: any = {}) {
	        return new AccountStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accountId = source["accountId"];
	        this.state = source["state"];
	        this.message = source["message"];
	        this.fetched = source["fetched"];
	        this.total = source["total"];
	        this.at = source["at"];
	    }
	}
	export class ConversationView {
	    conversation: store.Conversation;
	    messages: store.Message[];
	    hasMore: boolean;
	    drafts: store.Draft[];
	    participants: store.Address[];
	
	    static createFrom(source: any = {}) {
	        return new ConversationView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.conversation = this.convertValues(source["conversation"], store.Conversation);
	        this.messages = this.convertValues(source["messages"], store.Message);
	        this.hasMore = source["hasMore"];
	        this.drafts = this.convertValues(source["drafts"], store.Draft);
	        this.participants = this.convertValues(source["participants"], store.Address);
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
	export class NewAccountInput {
	    provider: string;
	    authType: string;
	    email: string;
	    displayName: string;
	    username: string;
	    password: string;
	    imapServer: string;
	    imapPort: number;
	    smtpServer: string;
	    smtpPort: number;
	
	    static createFrom(source: any = {}) {
	        return new NewAccountInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.authType = source["authType"];
	        this.email = source["email"];
	        this.displayName = source["displayName"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.imapServer = source["imapServer"];
	        this.imapPort = source["imapPort"];
	        this.smtpServer = source["smtpServer"];
	        this.smtpPort = source["smtpPort"];
	    }
	}
	export class SendResult {
	    draftId: string;
	    messageId: string;
	    conversationId: string;
	    status: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new SendResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.draftId = source["draftId"];
	        this.messageId = source["messageId"];
	        this.conversationId = source["conversationId"];
	        this.status = source["status"];
	        this.error = source["error"];
	    }
	}
	export class Settings {
	    composerMode: string;
	    theme: string;
	    notificationsEnabled: boolean;
	    dnd: boolean;
	    dndScheduled: boolean;
	    dndStart: string;
	    dndEnd: string;
	    dndUntil: number;
	    fallbackWindowDays: number;
	    initialSyncDays: number;
	    cacheLimitMB: number;
	    loadRemoteImages: boolean;
	    gravatar: boolean;
	    markReadDelaySec: number;
	    requestReadReceipts: boolean;
	    googleClientId: string;
	    googleClientSecret: string;
	    microsoftClientId: string;
	    shortcuts: Record<string, string>;
	    language: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.composerMode = source["composerMode"];
	        this.theme = source["theme"];
	        this.notificationsEnabled = source["notificationsEnabled"];
	        this.dnd = source["dnd"];
	        this.dndScheduled = source["dndScheduled"];
	        this.dndStart = source["dndStart"];
	        this.dndEnd = source["dndEnd"];
	        this.dndUntil = source["dndUntil"];
	        this.fallbackWindowDays = source["fallbackWindowDays"];
	        this.initialSyncDays = source["initialSyncDays"];
	        this.cacheLimitMB = source["cacheLimitMB"];
	        this.loadRemoteImages = source["loadRemoteImages"];
	        this.gravatar = source["gravatar"];
	        this.markReadDelaySec = source["markReadDelaySec"];
	        this.requestReadReceipts = source["requestReadReceipts"];
	        this.googleClientId = source["googleClientId"];
	        this.googleClientSecret = source["googleClientSecret"];
	        this.microsoftClientId = source["microsoftClientId"];
	        this.shortcuts = source["shortcuts"];
	        this.language = source["language"];
	    }
	}

}

export namespace store {
	
	export class Account {
	    id: string;
	    provider: string;
	    authType: string;
	    emailAddress: string;
	    displayName: string;
	    username: string;
	    imapServer: string;
	    imapPort: number;
	    smtpServer: string;
	    smtpPort: number;
	    color: string;
	    signature: string;
	    notify: boolean;
	    lastSyncedAt: number;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Account(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.provider = source["provider"];
	        this.authType = source["authType"];
	        this.emailAddress = source["emailAddress"];
	        this.displayName = source["displayName"];
	        this.username = source["username"];
	        this.imapServer = source["imapServer"];
	        this.imapPort = source["imapPort"];
	        this.smtpServer = source["smtpServer"];
	        this.smtpPort = source["smtpPort"];
	        this.color = source["color"];
	        this.signature = source["signature"];
	        this.notify = source["notify"];
	        this.lastSyncedAt = source["lastSyncedAt"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class Address {
	    name: string;
	    email: string;
	
	    static createFrom(source: any = {}) {
	        return new Address(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.email = source["email"];
	    }
	}
	export class Attachment {
	    id: string;
	    messageId: string;
	    filename: string;
	    mimeType: string;
	    sizeBytes: number;
	    contentId: string;
	    inline: boolean;
	    cached: boolean;
	    sentAt: number;
	    conversationId: string;
	
	    static createFrom(source: any = {}) {
	        return new Attachment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.messageId = source["messageId"];
	        this.filename = source["filename"];
	        this.mimeType = source["mimeType"];
	        this.sizeBytes = source["sizeBytes"];
	        this.contentId = source["contentId"];
	        this.inline = source["inline"];
	        this.cached = source["cached"];
	        this.sentAt = source["sentAt"];
	        this.conversationId = source["conversationId"];
	    }
	}
	export class Contact {
	    id: string;
	    name: string;
	    emailAddresses: string[];
	    avatarUrl: string;
	    notes: string;
	    accountId: string;
	    lastMessageAt: number;
	    messageCount: number;
	
	    static createFrom(source: any = {}) {
	        return new Contact(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.emailAddresses = source["emailAddresses"];
	        this.avatarUrl = source["avatarUrl"];
	        this.notes = source["notes"];
	        this.accountId = source["accountId"];
	        this.lastMessageAt = source["lastMessageAt"];
	        this.messageCount = source["messageCount"];
	    }
	}
	export class Conversation {
	    id: string;
	    accountId: string;
	    subject: string;
	    counterparts: string[];
	    counterpartName: string;
	    labelIds: string[];
	    lastMessageAt: number;
	    firstMessageAt: number;
	    messageCount: number;
	    unreadCount: number;
	    hasAttachment: boolean;
	    snippet: string;
	    lastDirection: string;
	    starred: boolean;
	    archived: boolean;
	    trashed: boolean;
	    spam: boolean;
	    hasDraft: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Conversation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.accountId = source["accountId"];
	        this.subject = source["subject"];
	        this.counterparts = source["counterparts"];
	        this.counterpartName = source["counterpartName"];
	        this.labelIds = source["labelIds"];
	        this.lastMessageAt = source["lastMessageAt"];
	        this.firstMessageAt = source["firstMessageAt"];
	        this.messageCount = source["messageCount"];
	        this.unreadCount = source["unreadCount"];
	        this.hasAttachment = source["hasAttachment"];
	        this.snippet = source["snippet"];
	        this.lastDirection = source["lastDirection"];
	        this.starred = source["starred"];
	        this.archived = source["archived"];
	        this.trashed = source["trashed"];
	        this.spam = source["spam"];
	        this.hasDraft = source["hasDraft"];
	    }
	}
	export class ContactDetail {
	    contact: Contact;
	    attachments: Attachment[];
	    conversations: Conversation[];
	
	    static createFrom(source: any = {}) {
	        return new ContactDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.contact = this.convertValues(source["contact"], Contact);
	        this.attachments = this.convertValues(source["attachments"], Attachment);
	        this.conversations = this.convertValues(source["conversations"], Conversation);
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
	
	export class DraftAttachment {
	    path: string;
	    filename: string;
	    mimeType: string;
	    sizeBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new DraftAttachment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.filename = source["filename"];
	        this.mimeType = source["mimeType"];
	        this.sizeBytes = source["sizeBytes"];
	    }
	}
	export class Draft {
	    id: string;
	    accountId: string;
	    conversationId: string;
	    mode: string;
	    to: string[];
	    cc: string[];
	    bcc: string[];
	    subject: string;
	    bodyHtml: string;
	    bodyText: string;
	    attachments: DraftAttachment[];
	    inReplyTo: string;
	    references: string[];
	    forwardOf: string;
	    status: string;
	    scheduledAt: number;
	    attempts: number;
	    nextAttemptAt: number;
	    lastError: string;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Draft(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.accountId = source["accountId"];
	        this.conversationId = source["conversationId"];
	        this.mode = source["mode"];
	        this.to = source["to"];
	        this.cc = source["cc"];
	        this.bcc = source["bcc"];
	        this.subject = source["subject"];
	        this.bodyHtml = source["bodyHtml"];
	        this.bodyText = source["bodyText"];
	        this.attachments = this.convertValues(source["attachments"], DraftAttachment);
	        this.inReplyTo = source["inReplyTo"];
	        this.references = source["references"];
	        this.forwardOf = source["forwardOf"];
	        this.status = source["status"];
	        this.scheduledAt = source["scheduledAt"];
	        this.attempts = source["attempts"];
	        this.nextAttemptAt = source["nextAttemptAt"];
	        this.lastError = source["lastError"];
	        this.updatedAt = source["updatedAt"];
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
	
	export class Label {
	    id: string;
	    accountId: string;
	    name: string;
	    color: string;
	    parentId: string;
	    isSystem: boolean;
	    unreadCount: number;
	
	    static createFrom(source: any = {}) {
	        return new Label(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.accountId = source["accountId"];
	        this.name = source["name"];
	        this.color = source["color"];
	        this.parentId = source["parentId"];
	        this.isSystem = source["isSystem"];
	        this.unreadCount = source["unreadCount"];
	    }
	}
	export class ListFilter {
	    view: string;
	    accountId: string;
	    labelId: string;
	    unread: boolean;
	    hasAttachment: boolean;
	    limit: number;
	    offset: number;
	
	    static createFrom(source: any = {}) {
	        return new ListFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.view = source["view"];
	        this.accountId = source["accountId"];
	        this.labelId = source["labelId"];
	        this.unread = source["unread"];
	        this.hasAttachment = source["hasAttachment"];
	        this.limit = source["limit"];
	        this.offset = source["offset"];
	    }
	}
	export class Message {
	    id: string;
	    conversationId: string;
	    accountId: string;
	    folder: string;
	    uid: number;
	    messageId: string;
	    inReplyTo: string;
	    references: string[];
	    from: Address;
	    to: Address[];
	    cc: Address[];
	    subject: string;
	    bodyText: string;
	    quotedText: string;
	    bodyHtml: string;
	    quotedHtml: string;
	    hasRemoteImages: boolean;
	    snippet: string;
	    sentAt: number;
	    direction: string;
	    isRead: boolean;
	    isReceipt: boolean;
	    seenAt: number;
	    attachments: Attachment[];
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.conversationId = source["conversationId"];
	        this.accountId = source["accountId"];
	        this.folder = source["folder"];
	        this.uid = source["uid"];
	        this.messageId = source["messageId"];
	        this.inReplyTo = source["inReplyTo"];
	        this.references = source["references"];
	        this.from = this.convertValues(source["from"], Address);
	        this.to = this.convertValues(source["to"], Address);
	        this.cc = this.convertValues(source["cc"], Address);
	        this.subject = source["subject"];
	        this.bodyText = source["bodyText"];
	        this.quotedText = source["quotedText"];
	        this.bodyHtml = source["bodyHtml"];
	        this.quotedHtml = source["quotedHtml"];
	        this.hasRemoteImages = source["hasRemoteImages"];
	        this.snippet = source["snippet"];
	        this.sentAt = source["sentAt"];
	        this.direction = source["direction"];
	        this.isRead = source["isRead"];
	        this.isReceipt = source["isReceipt"];
	        this.seenAt = source["seenAt"];
	        this.attachments = this.convertValues(source["attachments"], Attachment);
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
	export class MessageHit {
	    messageId: string;
	    conversationId: string;
	    accountId: string;
	    subject: string;
	    from: Address;
	    snippet: string;
	    sentAt: number;
	
	    static createFrom(source: any = {}) {
	        return new MessageHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.messageId = source["messageId"];
	        this.conversationId = source["conversationId"];
	        this.accountId = source["accountId"];
	        this.subject = source["subject"];
	        this.from = this.convertValues(source["from"], Address);
	        this.snippet = source["snippet"];
	        this.sentAt = source["sentAt"];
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
	export class SearchQuery {
	    text: string;
	    accountId: string;
	    labelId: string;
	    from: string;
	    dateFrom: number;
	    dateTo: number;
	    hasAttachment: boolean;
	    limit: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchQuery(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.accountId = source["accountId"];
	        this.labelId = source["labelId"];
	        this.from = source["from"];
	        this.dateFrom = source["dateFrom"];
	        this.dateTo = source["dateTo"];
	        this.hasAttachment = source["hasAttachment"];
	        this.limit = source["limit"];
	    }
	}
	export class SearchResults {
	    conversations: Conversation[];
	    messages: MessageHit[];
	    attachments: Attachment[];
	    contacts: Contact[];
	    tookMs: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchResults(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.conversations = this.convertValues(source["conversations"], Conversation);
	        this.messages = this.convertValues(source["messages"], MessageHit);
	        this.attachments = this.convertValues(source["attachments"], Attachment);
	        this.contacts = this.convertValues(source["contacts"], Contact);
	        this.tookMs = source["tookMs"];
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


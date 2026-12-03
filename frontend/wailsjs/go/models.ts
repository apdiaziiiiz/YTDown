export namespace models {
	
	export class PlaylistEntry {
	    index: number;
	    id: string;
	    title: string;
	    url: string;
	    channel: string;
	    duration: string;
	    thumbnail: string;
	    status: string;
	    available: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PlaylistEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.id = source["id"];
	        this.title = source["title"];
	        this.url = source["url"];
	        this.channel = source["channel"];
	        this.duration = source["duration"];
	        this.thumbnail = source["thumbnail"];
	        this.status = source["status"];
	        this.available = source["available"];
	    }
	}
	export class PlaylistInfo {
	    id: string;
	    url: string;
	    title: string;
	    channel: string;
	    thumbnail: string;
	    totalVideos: number;
	    entries: PlaylistEntry[];
	
	    static createFrom(source: any = {}) {
	        return new PlaylistInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.url = source["url"];
	        this.title = source["title"];
	        this.channel = source["channel"];
	        this.thumbnail = source["thumbnail"];
	        this.totalVideos = source["totalVideos"];
	        this.entries = this.convertValues(source["entries"], PlaylistEntry);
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
	export class VideoInfo {
	    id: string;
	    url: string;
	    title: string;
	    channel: string;
	    duration: string;
	    thumbnail: string;
	    resolutions: string[];
	    hasAudioStreams: boolean;
	    supportedFormats: string[];
	
	    static createFrom(source: any = {}) {
	        return new VideoInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.url = source["url"];
	        this.title = source["title"];
	        this.channel = source["channel"];
	        this.duration = source["duration"];
	        this.thumbnail = source["thumbnail"];
	        this.resolutions = source["resolutions"];
	        this.hasAudioStreams = source["hasAudioStreams"];
	        this.supportedFormats = source["supportedFormats"];
	    }
	}
	export class AnalyzeResult {
	    type: string;
	    video?: VideoInfo;
	    playlist?: PlaylistInfo;
	
	    static createFrom(source: any = {}) {
	        return new AnalyzeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.video = this.convertValues(source["video"], VideoInfo);
	        this.playlist = this.convertValues(source["playlist"], PlaylistInfo);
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
	export class AppConfig {
	    downloadDir: string;
	    defaultMode: string;
	    defaultQuality: string;
	    defaultVideoFormat: string;
	    defaultAudioFormat: string;
	    maxConcurrentDownloads: number;
	    theme: string;
	    ytDlpPath: string;
	    ffmpegPath: string;
	    checkClipboard: boolean;
	    historyRetention: number;
	
	    static createFrom(source: any = {}) {
	        return new AppConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.downloadDir = source["downloadDir"];
	        this.defaultMode = source["defaultMode"];
	        this.defaultQuality = source["defaultQuality"];
	        this.defaultVideoFormat = source["defaultVideoFormat"];
	        this.defaultAudioFormat = source["defaultAudioFormat"];
	        this.maxConcurrentDownloads = source["maxConcurrentDownloads"];
	        this.theme = source["theme"];
	        this.ytDlpPath = source["ytDlpPath"];
	        this.ffmpegPath = source["ffmpegPath"];
	        this.checkClipboard = source["checkClipboard"];
	        this.historyRetention = source["historyRetention"];
	    }
	}
	export class DownloadRequest {
	    title: string;
	    url: string;
	    mode: string;
	    quality: string;
	    format: string;
	    saveDir: string;
	    playlistTitle?: string;
	    playlistIndex?: number;
	
	    static createFrom(source: any = {}) {
	        return new DownloadRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.url = source["url"];
	        this.mode = source["mode"];
	        this.quality = source["quality"];
	        this.format = source["format"];
	        this.saveDir = source["saveDir"];
	        this.playlistTitle = source["playlistTitle"];
	        this.playlistIndex = source["playlistIndex"];
	    }
	}
	export class DownloadStage {
	    key: string;
	    name: string;
	    status: string;
	    progress: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new DownloadStage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.status = source["status"];
	        this.progress = source["progress"];
	        this.error = source["error"];
	    }
	}
	export class HistoryItem {
	    id: string;
	    title: string;
	    url: string;
	    mode: string;
	    format: string;
	    quality: string;
	    fileSize: string;
	    filePath: string;
	    saveDir: string;
	    status: string;
	    error?: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.url = source["url"];
	        this.mode = source["mode"];
	        this.format = source["format"];
	        this.quality = source["quality"];
	        this.fileSize = source["fileSize"];
	        this.filePath = source["filePath"];
	        this.saveDir = source["saveDir"];
	        this.status = source["status"];
	        this.error = source["error"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class PlaylistDownloadRequest {
	    playlistId: string;
	    url: string;
	    title: string;
	    thumbnail: string;
	    mode: string;
	    quality: string;
	    format: string;
	    saveDir: string;
	    entries: PlaylistEntry[];
	
	    static createFrom(source: any = {}) {
	        return new PlaylistDownloadRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.playlistId = source["playlistId"];
	        this.url = source["url"];
	        this.title = source["title"];
	        this.thumbnail = source["thumbnail"];
	        this.mode = source["mode"];
	        this.quality = source["quality"];
	        this.format = source["format"];
	        this.saveDir = source["saveDir"];
	        this.entries = this.convertValues(source["entries"], PlaylistEntry);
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
	
	export class PlaylistQueueItem {
	    id: string;
	    playlistId: string;
	    index: number;
	    videoId: string;
	    title: string;
	    url: string;
	    duration: string;
	    thumbnail: string;
	    mode: string;
	    quality: string;
	    format: string;
	    saveDir: string;
	    filePath?: string;
	    status: string;
	    progress: number;
	    speed: string;
	    eta: string;
	    statusText: string;
	    currentStage?: string;
	    failedStage?: string;
	    stages?: DownloadStage[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new PlaylistQueueItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.playlistId = source["playlistId"];
	        this.index = source["index"];
	        this.videoId = source["videoId"];
	        this.title = source["title"];
	        this.url = source["url"];
	        this.duration = source["duration"];
	        this.thumbnail = source["thumbnail"];
	        this.mode = source["mode"];
	        this.quality = source["quality"];
	        this.format = source["format"];
	        this.saveDir = source["saveDir"];
	        this.filePath = source["filePath"];
	        this.status = source["status"];
	        this.progress = source["progress"];
	        this.speed = source["speed"];
	        this.eta = source["eta"];
	        this.statusText = source["statusText"];
	        this.currentStage = source["currentStage"];
	        this.failedStage = source["failedStage"];
	        this.stages = this.convertValues(source["stages"], DownloadStage);
	        this.error = source["error"];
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
	export class PlaylistHistoryItem {
	    id: string;
	    playlistId: string;
	    title: string;
	    url: string;
	    thumbnail: string;
	    mode: string;
	    format: string;
	    quality: string;
	    saveDir: string;
	    status: string;
	    totalVideos: number;
	    downloadedVideos: number;
	    failedVideos: number;
	    skippedVideos: number;
	    items: PlaylistQueueItem[];
	    createdAt: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new PlaylistHistoryItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.playlistId = source["playlistId"];
	        this.title = source["title"];
	        this.url = source["url"];
	        this.thumbnail = source["thumbnail"];
	        this.mode = source["mode"];
	        this.format = source["format"];
	        this.quality = source["quality"];
	        this.saveDir = source["saveDir"];
	        this.status = source["status"];
	        this.totalVideos = source["totalVideos"];
	        this.downloadedVideos = source["downloadedVideos"];
	        this.failedVideos = source["failedVideos"];
	        this.skippedVideos = source["skippedVideos"];
	        this.items = this.convertValues(source["items"], PlaylistQueueItem);
	        this.createdAt = source["createdAt"];
	        this.error = source["error"];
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
	
	export class PlaylistQueue {
	    id: string;
	    playlistId: string;
	    url: string;
	    title: string;
	    thumbnail: string;
	    mode: string;
	    quality: string;
	    format: string;
	    baseSaveDir: string;
	    saveDir: string;
	    status: string;
	    progress: number;
	    totalVideos: number;
	    completedVideos: number;
	    failedVideos: number;
	    skippedVideos: number;
	    items: PlaylistQueueItem[];
	    createdAt: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new PlaylistQueue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.playlistId = source["playlistId"];
	        this.url = source["url"];
	        this.title = source["title"];
	        this.thumbnail = source["thumbnail"];
	        this.mode = source["mode"];
	        this.quality = source["quality"];
	        this.format = source["format"];
	        this.baseSaveDir = source["baseSaveDir"];
	        this.saveDir = source["saveDir"];
	        this.status = source["status"];
	        this.progress = source["progress"];
	        this.totalVideos = source["totalVideos"];
	        this.completedVideos = source["completedVideos"];
	        this.failedVideos = source["failedVideos"];
	        this.skippedVideos = source["skippedVideos"];
	        this.items = this.convertValues(source["items"], PlaylistQueueItem);
	        this.createdAt = source["createdAt"];
	        this.error = source["error"];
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
	
	export class QueueItem {
	    id: string;
	    title: string;
	    url: string;
	    mode: string;
	    quality: string;
	    format: string;
	    saveDir: string;
	    filePath?: string;
	    playlistId?: string;
	    playlistIndex?: number;
	    status: string;
	    progress: number;
	    speed: string;
	    eta: string;
	    statusText: string;
	    currentStage?: string;
	    failedStage?: string;
	    stages?: DownloadStage[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new QueueItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.url = source["url"];
	        this.mode = source["mode"];
	        this.quality = source["quality"];
	        this.format = source["format"];
	        this.saveDir = source["saveDir"];
	        this.filePath = source["filePath"];
	        this.playlistId = source["playlistId"];
	        this.playlistIndex = source["playlistIndex"];
	        this.status = source["status"];
	        this.progress = source["progress"];
	        this.speed = source["speed"];
	        this.eta = source["eta"];
	        this.statusText = source["statusText"];
	        this.currentStage = source["currentStage"];
	        this.failedStage = source["failedStage"];
	        this.stages = this.convertValues(source["stages"], DownloadStage);
	        this.error = source["error"];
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
	export class ToolInfo {
	    name: string;
	    available: boolean;
	    version: string;
	    path: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ToolInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.available = source["available"];
	        this.version = source["version"];
	        this.path = source["path"];
	        this.error = source["error"];
	    }
	}
	export class ToolUpdateInfo {
	    name: string;
	    currentVersion: string;
	    latestVersion: string;
	    updateAvailable: boolean;
	    releaseUrl: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ToolUpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.updateAvailable = source["updateAvailable"];
	        this.releaseUrl = source["releaseUrl"];
	        this.error = source["error"];
	    }
	}
	export class ToolsStatus {
	    ytDlp: ToolInfo;
	    ffmpeg: ToolInfo;
	
	    static createFrom(source: any = {}) {
	        return new ToolsStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ytDlp = this.convertValues(source["ytDlp"], ToolInfo);
	        this.ffmpeg = this.convertValues(source["ffmpeg"], ToolInfo);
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


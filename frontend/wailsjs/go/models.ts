export namespace models {
	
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
	    }
	}
	export class DownloadRequest {
	    title: string;
	    url: string;
	    mode: string;
	    quality: string;
	    format: string;
	    saveDir: string;
	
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
	export class QueueItem {
	    id: string;
	    title: string;
	    url: string;
	    mode: string;
	    quality: string;
	    format: string;
	    saveDir: string;
	    status: string;
	    progress: number;
	    speed: string;
	    eta: string;
	    statusText: string;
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
	        this.status = source["status"];
	        this.progress = source["progress"];
	        this.speed = source["speed"];
	        this.eta = source["eta"];
	        this.statusText = source["statusText"];
	        this.error = source["error"];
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

}


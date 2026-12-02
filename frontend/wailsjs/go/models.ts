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


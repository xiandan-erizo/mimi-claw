export namespace model {
	
	export class ThemeCaps {
	    bubble: boolean;
	    pointerEvents: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ThemeCaps(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bubble = source["bubble"];
	        this.pointerEvents = source["pointerEvents"];
	    }
	}
	export class ThemeEntry {
	    css?: string;
	    html?: string;
	
	    static createFrom(source: any = {}) {
	        return new ThemeEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.css = source["css"];
	        this.html = source["html"];
	    }
	}
	export class ThemeInfo {
	    id: string;
	    name: string;
	    renderer: string;
	    entry: ThemeEntry;
	    stateMap: Record<string, string>;
	    capabilities: ThemeCaps;
	
	    static createFrom(source: any = {}) {
	        return new ThemeInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.renderer = source["renderer"];
	        this.entry = this.convertValues(source["entry"], ThemeEntry);
	        this.stateMap = source["stateMap"];
	        this.capabilities = this.convertValues(source["capabilities"], ThemeCaps);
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


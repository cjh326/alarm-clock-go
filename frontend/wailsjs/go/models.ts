export namespace main {
	
	export class Alarm {
	    id: string;
	    title: string;
	    note: string;
	    enabled: boolean;
	    repeat: string;
	    date?: string;
	    time: string;
	    weekdays?: number[];
	    lastFired?: string;
	    musicPath?: string;
	
	    static createFrom(source: any = {}) {
	        return new Alarm(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.note = source["note"];
	        this.enabled = source["enabled"];
	        this.repeat = source["repeat"];
	        this.date = source["date"];
	        this.time = source["time"];
	        this.weekdays = source["weekdays"];
	        this.lastFired = source["lastFired"];
	        this.musicPath = source["musicPath"];
	    }
	}
	export class BatchGenReq {
	    title: string;
	    note: string;
	    repeat: string;
	    startDate: string;
	    endDate: string;
	    timeList: string[];
	    rangeStart: string;
	    rangeEnd: string;
	    intervalMin: number;
	    weekdays: number[];
	
	    static createFrom(source: any = {}) {
	        return new BatchGenReq(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.note = source["note"];
	        this.repeat = source["repeat"];
	        this.startDate = source["startDate"];
	        this.endDate = source["endDate"];
	        this.timeList = source["timeList"];
	        this.rangeStart = source["rangeStart"];
	        this.rangeEnd = source["rangeEnd"];
	        this.intervalMin = source["intervalMin"];
	        this.weekdays = source["weekdays"];
	    }
	}
	export class Settings {
	    theme: string;
	    musicPath: string;
	    volume: number;
	    alertBg: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.musicPath = source["musicPath"];
	        this.volume = source["volume"];
	    }
	}

}


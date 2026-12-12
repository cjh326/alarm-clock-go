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
	export class HolidayView {
	    name: string;
	    start: string;
	    end: string;
	    days: number;
	    workdays?: string[];
	    status: string;
	    daysUntil: number;
	
	    static createFrom(source: any = {}) {
	        return new HolidayView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.start = source["start"];
	        this.end = source["end"];
	        this.days = source["days"];
	        this.workdays = source["workdays"];
	        this.status = source["status"];
	        this.daysUntil = source["daysUntil"];
	    }
	}
	export class Note {
	    id: string;
	    content: string;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Note(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.content = source["content"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class Settings {
	    theme: string;
	    musicPath: string;
	    volume: number;
	    alertBg: string;
	    accentColor: string;
	    wakeEnabled: boolean;
	    autoStopMin: number;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.musicPath = source["musicPath"];
	        this.volume = source["volume"];
	        this.alertBg = source["alertBg"];
	        this.accentColor = source["accentColor"];
	    }
	}

}


export class Countday {
  createdAt: string;
  date: string;
  id: string;
  pinned: boolean;
  repeatYearly: boolean;
  title: string;

  static createFrom(source: any = {}) {
    return new Countday(source);
  }

  constructor(source: any = {}) {
    if ('string' === typeof source) source = JSON.parse(source);
    this.createdAt = source["createdAt"];
    this.date = source["date"];
    this.id = source["id"];
    this.pinned = source["pinned"];
    this.repeatYearly = source["repeatYearly"];
    this.title = source["title"];
  }
}

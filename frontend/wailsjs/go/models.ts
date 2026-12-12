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
	    tag?: string;
	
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
	        this.tag = source["tag"];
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
	export class CdItemView {
	    id: string;
	    title: string;
	    end: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new CdItemView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.end = source["end"];
	        this.total = source["total"];
	    }
	}
	export class Countday {
	    id: string;
	    title: string;
	    date: string;
	    repeatYearly: boolean;
	    pinned: boolean;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Countday(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.date = source["date"];
	        this.repeatYearly = source["repeatYearly"];
	        this.pinned = source["pinned"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class HistEntry {
	    time: string;
	    kind: string;
	    title: string;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new HistEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.kind = source["kind"];
	        this.title = source["title"];
	        this.note = source["note"];
	    }
	}
	export class HolidayCalendar {
	    holidays: Record<string, string>;
	    workdays: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new HolidayCalendar(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.holidays = source["holidays"];
	        this.workdays = source["workdays"];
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
	    cdWidgetOn: boolean;
	    cdWidgetAlwaysOn: boolean;
	    snoozeMin: number;
	    snoozeMax: number;
	    snoozeOff: boolean;
	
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
	        this.wakeEnabled = source["wakeEnabled"];
	        this.autoStopMin = source["autoStopMin"];
	        this.cdWidgetOn = source["cdWidgetOn"];
	        this.cdWidgetAlwaysOn = source["cdWidgetAlwaysOn"];
	        this.snoozeMin = source["snoozeMin"];
	        this.snoozeMax = source["snoozeMax"];
	        this.snoozeOff = source["snoozeOff"];
	    }
	}

}


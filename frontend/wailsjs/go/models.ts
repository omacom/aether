export namespace color {
	
	export class AuditOptions {
	    minDE: number;
	    minFgContrast: number;
	    minAnsiContrast: number;
	
	    static createFrom(source: any = {}) {
	        return new AuditOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.minDE = source["minDE"];
	        this.minFgContrast = source["minFgContrast"];
	        this.minAnsiContrast = source["minAnsiContrast"];
	    }
	}
	export class SurfaceStep {
	    from: string;
	    to: string;
	    deltaL: number;
	    deltaE: number;
	
	    static createFrom(source: any = {}) {
	        return new SurfaceStep(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.deltaL = source["deltaL"];
	        this.deltaE = source["deltaE"];
	    }
	}
	export class ClosePair {
	    keyA: string;
	    hexA: string;
	    keyB: string;
	    hexB: string;
	    deltaE: number;
	
	    static createFrom(source: any = {}) {
	        return new ClosePair(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.keyA = source["keyA"];
	        this.hexA = source["hexA"];
	        this.keyB = source["keyB"];
	        this.hexB = source["hexB"];
	        this.deltaE = source["deltaE"];
	    }
	}
	export class ContrastCheck {
	    key: string;
	    hex: string;
	    ratio: number;
	    threshold: number;
	    grade: string;
	    pass: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ContrastCheck(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.hex = source["hex"];
	        this.ratio = source["ratio"];
	        this.threshold = source["threshold"];
	        this.grade = source["grade"];
	        this.pass = source["pass"];
	    }
	}
	export class AuditReport {
	    backgroundHex: string;
	    backgroundLuminance: number;
	    foregroundHex: string;
	    foregroundLuminance: number;
	    foregroundContrast: number;
	    foregroundGrade: string;
	    checks: ContrastCheck[];
	    failingContrast: ContrastCheck[];
	    closePairs: ClosePair[];
	    bluishKeys: string[];
	    surfaceSteps: SurfaceStep[];
	    pass: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AuditReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.backgroundHex = source["backgroundHex"];
	        this.backgroundLuminance = source["backgroundLuminance"];
	        this.foregroundHex = source["foregroundHex"];
	        this.foregroundLuminance = source["foregroundLuminance"];
	        this.foregroundContrast = source["foregroundContrast"];
	        this.foregroundGrade = source["foregroundGrade"];
	        this.checks = this.convertValues(source["checks"], ContrastCheck);
	        this.failingContrast = this.convertValues(source["failingContrast"], ContrastCheck);
	        this.closePairs = this.convertValues(source["closePairs"], ClosePair);
	        this.bluishKeys = source["bluishKeys"];
	        this.surfaceSteps = this.convertValues(source["surfaceSteps"], SurfaceStep);
	        this.pass = source["pass"];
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
	
	
	export class GroupShift {
	    lightness: number;
	    chromaScale: number;
	    chromaShift: number;
	    shiftA: number;
	    shiftB: number;
	    hueShift: number;
	    towardHex?: string;
	    towardAmount?: number;
	    surfaceSpread?: number;
	
	    static createFrom(source: any = {}) {
	        return new GroupShift(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lightness = source["lightness"];
	        this.chromaScale = source["chromaScale"];
	        this.chromaShift = source["chromaShift"];
	        this.shiftA = source["shiftA"];
	        this.shiftB = source["shiftB"];
	        this.hueShift = source["hueShift"];
	        this.towardHex = source["towardHex"];
	        this.towardAmount = source["towardAmount"];
	        this.surfaceSpread = source["surfaceSpread"];
	    }
	}

}

export namespace extraction {
	
	export class WeightedColor {
	    hex: string;
	    weight: number;
	
	    static createFrom(source: any = {}) {
	        return new WeightedColor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hex = source["hex"];
	        this.weight = source["weight"];
	    }
	}

}

export namespace ipc {
	
	export class Request {
	    cmd: string;
	    params?: number[];
	
	    static createFrom(source: any = {}) {
	        return new Request(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cmd = source["cmd"];
	        this.params = source["params"];
	    }
	}
	export class Response {
	    ok: boolean;
	    error?: string;
	    data?: number[];
	
	    static createFrom(source: any = {}) {
	        return new Response(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.error = source["error"];
	        this.data = source["data"];
	    }
	}

}

export namespace main {
	
	export class Variant {
	    name: string;
	    description?: string;
	    mode: string;
	    colors: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new Variant(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.mode = source["mode"];
	        this.colors = source["colors"];
	    }
	}
	export class EditorSnapshot {
	    themeName: string;
	    themeDir: string;
	    colorsPath: string;
	    isWritable: boolean;
	    isOmarchyTheme: boolean;
	    mode: string;
	    baseColors: Record<string, string>;
	    colors: Record<string, string>;
	    explicitKeys: string[];
	    nativeColors: Record<string, string>;
	    shifts: Record<string, color.GroupShift>;
	    lockedKeys: Record<string, boolean>;
	    wallpapers: string[];
	    activeWallpaper: string;
	    variants: Variant[];
	    activeVariant: string;
	    appOverrides: Record<string, any>;
	    handWrittenApps: string[];
	    dirty: boolean;
	    audit: color.AuditReport;
	
	    static createFrom(source: any = {}) {
	        return new EditorSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.themeName = source["themeName"];
	        this.themeDir = source["themeDir"];
	        this.colorsPath = source["colorsPath"];
	        this.isWritable = source["isWritable"];
	        this.isOmarchyTheme = source["isOmarchyTheme"];
	        this.mode = source["mode"];
	        this.baseColors = source["baseColors"];
	        this.colors = source["colors"];
	        this.explicitKeys = source["explicitKeys"];
	        this.nativeColors = source["nativeColors"];
	        this.shifts = this.convertValues(source["shifts"], color.GroupShift, true);
	        this.lockedKeys = source["lockedKeys"];
	        this.wallpapers = source["wallpapers"];
	        this.activeWallpaper = source["activeWallpaper"];
	        this.variants = this.convertValues(source["variants"], Variant);
	        this.activeVariant = source["activeVariant"];
	        this.appOverrides = source["appOverrides"];
	        this.handWrittenApps = source["handWrittenApps"];
	        this.dirty = source["dirty"];
	        this.audit = this.convertValues(source["audit"], color.AuditReport);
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
	export class FixContrastResult {
	    colors: Record<string, string>;
	    changed: string[];
	    audit: color.AuditReport;
	
	    static createFrom(source: any = {}) {
	        return new FixContrastResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.colors = source["colors"];
	        this.changed = source["changed"];
	        this.audit = this.convertValues(source["audit"], color.AuditReport);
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
	export class SaveThemeRequest {
	    path?: string;
	    mode?: string;
	    colors?: Record<string, string>;
	    nativeColors?: Record<string, string>;
	    archiveBackup?: boolean;
	    appOverrides?: Record<string, any>;
	    apply?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SaveThemeRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.mode = source["mode"];
	        this.colors = source["colors"];
	        this.nativeColors = source["nativeColors"];
	        this.archiveBackup = source["archiveBackup"];
	        this.appOverrides = source["appOverrides"];
	        this.apply = source["apply"];
	    }
	}
	export class SaveThemeResult {
	    savedPath: string;
	    backupPath?: string;
	    applied: boolean;
	    state: EditorSnapshot;
	
	    static createFrom(source: any = {}) {
	        return new SaveThemeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.savedPath = source["savedPath"];
	        this.backupPath = source["backupPath"];
	        this.applied = source["applied"];
	        this.state = this.convertValues(source["state"], EditorSnapshot);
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
	export class SyncEditorRequest {
	    mode: string;
	    baseColors: Record<string, string>;
	    colors: Record<string, string>;
	    nativeColors: Record<string, string>;
	    shifts: Record<string, color.GroupShift>;
	    lockedKeys: Record<string, boolean>;
	    activeWallpaper: string;
	    variants: Variant[];
	    activeVariant: string;
	    appOverrides: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new SyncEditorRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.baseColors = source["baseColors"];
	        this.colors = source["colors"];
	        this.nativeColors = source["nativeColors"];
	        this.shifts = this.convertValues(source["shifts"], color.GroupShift, true);
	        this.lockedKeys = source["lockedKeys"];
	        this.activeWallpaper = source["activeWallpaper"];
	        this.variants = this.convertValues(source["variants"], Variant);
	        this.activeVariant = source["activeVariant"];
	        this.appOverrides = source["appOverrides"];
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

export namespace omarchy {
	
	export class OverrideApp {
	    id: string;
	    label: string;
	    file: string;
	    keys: string[];
	
	    static createFrom(source: any = {}) {
	        return new OverrideApp(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.file = source["file"];
	        this.keys = source["keys"];
	    }
	}
	export class Support {
	    state: string;
	    output: string;
	    lines: string[];
	
	    static createFrom(source: any = {}) {
	        return new Support(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.output = source["output"];
	        this.lines = source["lines"];
	    }
	}
	export class ThemeSummary {
	    name: string;
	    path: string;
	    realPath: string;
	    mode: string;
	    background: string;
	    foreground: string;
	    accent: string;
	    wallpaperCount: number;
	    isCurrent: boolean;
	    isWritable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ThemeSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.realPath = source["realPath"];
	        this.mode = source["mode"];
	        this.background = source["background"];
	        this.foreground = source["foreground"];
	        this.accent = source["accent"];
	        this.wallpaperCount = source["wallpaperCount"];
	        this.isCurrent = source["isCurrent"];
	        this.isWritable = source["isWritable"];
	    }
	}

}


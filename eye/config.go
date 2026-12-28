// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

// Package eye baut aus einer Konfiguration das optische System des Auges
// (inkl. Korrekturen, Implantaten und Pathologien).
// Einheiten der Konfiguration: Dicken in µm, Längen in mm, Brechkräfte in dpt, Winkel in Grad.
package eye

type Config struct {
	Eye          EyeCfg    `json:"eye"`
	Cornea       CorneaCfg `json:"cornea"`
	Keratoplasty KPCfg     `json:"keratoplasty"`
	Lens         LensCfg   `json:"lens"`
	AddOn        AddOnCfg  `json:"addon"`
	PCO          PCOCfg    `json:"pco"`
	Spectacles   SpecCfg   `json:"spectacles"`
	Contact      CLCfg     `json:"contact"`
	View         ViewCfg   `json:"view"`
	Sim          SimCfg    `json:"sim"`
	Image        ImageCfg  `json:"image"`
}

type EyeCfg struct {
	AxialLength float64 `json:"axialLength"` // mm, Tränenfilm-Scheitel bis Netzhaut (Fovea)
	ACD         float64 `json:"acd"`         // mm, Endothel bis Linsenvorderfläche (phak); 0 = Modellwert
	RetinaR     float64 `json:"retinaR"`     // mm (negativ, konkav)
	IrisPlane   float64 `json:"irisPlane"`   // mm hinter Hornhautscheitel (nur pseudophak/aphak)
	NAqueous    float64 `json:"nAqueous"`
	NVitreous   float64 `json:"nVitreous"`
	VAqueous    float64 `json:"vAqueous"`
	VVitreous   float64 `json:"vVitreous"`
}

type CorneaCfg struct {
	TearUm  float64 `json:"tearUm"`
	EpiUm   float64 `json:"epiUm"`
	CCTUm   float64 `json:"cctUm"` // zentrale Pachymetrie ohne Tränenfilm
	DMUm    float64 `json:"dmUm"`
	EndoUm  float64 `json:"endoUm"`
	NTear   float64 `json:"nTear"`
	NEpi    float64 `json:"nEpi"`
	NStroma float64 `json:"nStroma"`
	NDM     float64 `json:"nDM"`
	NEndo   float64 `json:"nEndo"`
	VCornea float64 `json:"vCornea"`

	AntRFlat   float64 `json:"antRFlat"`
	AntRSteep  float64 `json:"antRSteep"`
	AntAxis    float64 `json:"antAxis"` // Achse des flachen Meridians
	AntQ       float64 `json:"antQ"`
	PostRFlat  float64 `json:"postRFlat"`
	PostRSteep float64 `json:"postRSteep"`
	PostAxis   float64 `json:"postAxis"`
	PostQ      float64 `json:"postQ"`

	Keratoconus KCCfg         `json:"keratoconus"`
	Fuchs       FuchsCfg      `json:"fuchs"`
	Sicca       SiccaCfg      `json:"sicca"`
	EBMD        EBMDCfg       `json:"ebmd"`
	Refractive  RefractiveCfg `json:"refractive"` // Zustand nach LASIK / PRK / SMILE
	CAIRS       CAIRSCfg      `json:"cairs"`      // allogenes intrastromales Ringsegment bei Keratokonus
	extraBumps  []bumpLayer   // aus Krankheitsbildern abgeleitete Punktbefunde (intern)
	roughZones  []roughZone   // aus Krankheitsbildern abgeleitete raue Oberflächenbereiche (intern)
	postEdema   postEdema     // Rückflächenform beim Fuchs-Ödem (intern)
	Maps        MapsCfg       `json:"maps"`
	TearBreakup ScreenCfg     `json:"tearBreakup"`
	Guttae      GuttaeCfg     `json:"guttae"`
	Folds       FoldsCfg      `json:"folds"`
	Haze        ScreenCfg     `json:"haze"`
	Layers      []LayerMap    `json:"layers"` // gezeichnete/importierte Befunde (Editor)
	Editor      interface{}   `json:"editor"` // Zeichenprojekt des Editors (nur für die Oberfläche)
}

// KCCfg: synthetischer Keratokonus (gaußförmige Vorwölbung).
type KCCfg struct {
	Enable     bool    `json:"enable"`
	AntUm      float64 `json:"antUm"`  // Vorwölbung Stroma-Vorderfläche (µm)
	PostUm     float64 `json:"postUm"` // Vorwölbung Rückfläche (µm)
	X          float64 `json:"x"`      // Konusposition (mm)
	Y          float64 `json:"y"`
	SigmaMm    float64 `json:"sigmaMm"`
	EpiCompPct float64 `json:"epiCompPct"` // Epithel-Kompensation (Remodelling) in %
	// Kopplung Krümmung ↔ Dicke: Stadium (Amsler-Krumeich 1–4) oder Kmax setzen die Vorwölbung,
	// die dünnste Pachymetrie folgt aus Kmax (oder wird vorgegeben). 0 = Werte oben manuell.
	PostSigmaMm float64 `json:"postSigmaMm"` // Breite der Rückflächen-Vorwölbung (0 = wie vorn)
	Stage       int     `json:"stage"`
	KmaxD       float64 `json:"kmaxD"`
	MinPachyUm  float64 `json:"minPachyUm"`
}

// FuchsCfg: Fuchs-Endotheldystrophie nach modifiziertem Krachmer-Stadium (0–6).
// Das Stadium bestimmt Guttae (Fläche, Dichte) und – gekoppelt – Hornhautdicke, Stromatrübung und Bullae.
type FuchsCfg struct {
	Enable        bool    `json:"enable"`
	Grade         int     `json:"grade"`
	MeasuredCCTUm float64 `json:"measuredCctUm"` // > 0: gemessene Pachymetrie statt der aus dem Stadium abgeleiteten
	Seed          int64   `json:"seed"`
	// Präoperativer Scheimpflug-Befund (Pentacam); 0 bzw. "" = aus Stadium/Pachymetrie des Modells
	PostDepressionUm  float64   `json:"postDepressionUm"`  // fokale hintere Depression (µm); legt die Rückflächen-Vorwölbung fest
	Isopachs          string    `json:"isopachs"`          // "" (Modell) | "parallel" | "nonparallel"
	AntBackscatterSU  float64   `json:"antBackscatterSu"`  // standardisiert, vorn 120 µm, 2 mm Ø
	PostBackscatterSU float64   `json:"postBackscatterSu"` // standardisiert, hinten 60 µm, 2 mm Ø
	Zander            ZanderCfg `json:"zander"`            // veraltet (wird ignoriert)
}

// EBMDCfg: Map-Dot-Fingerprint-Dystrophie (epitheliale Basalmembrandystrophie), Schweregrad 1–3.
type EBMDCfg struct {
	Enable  bool  `json:"enable"`
	Grade   int   `json:"grade"`
	Central bool  `json:"central"` // Zentrum (optische Achse) betroffen
	State   int64 `json:"state"`   // Tag/Zustand: wechselt die Form der Epitheloberfläche (Schwankung)
	Seed    int64 `json:"seed"`    // Lage der Areale
}

// SiccaCfg: trockenes Auge. Der Oxford-Grad (0–5) beschreibt die Epitheldefekte (Färbung),
// die Tränenfilmstabilität (Aufrisszeit, Zeit seit Lidschlag) wird getrennt eingestellt.
type SiccaCfg struct {
	Enable bool    `json:"enable"`
	Oxford int     `json:"oxford"`
	TBUTs  float64 `json:"tbutS"`  // Tränenfilm-Aufrisszeit (s), 0 = stabil
	BlinkS float64 `json:"blinkS"` // Zeit seit dem letzten Lidschlag (s)
	Blink  int64   `json:"blink"`  // Nr. des Lidschlags (Aufrissmuster); 0 = bei jeder Simulation neu
	Seed   int64   `json:"seed"`
}

type MapCfg struct {
	Enable bool    `json:"enable"`
	CSV    string  `json:"csv"`
	Kind   string  `json:"kind"`  // "elevation_bfs" | "elevation_abs" | "thickness"
	Units  string  `json:"units"` // "um" | "mm"
	BFSR   float64 `json:"bfsR"`
	Invert bool    `json:"invert"`
	Step   float64 `json:"step"` // Rasterweite mm falls keine Kopfzeile
}

type MapsCfg struct {
	Anterior  MapCfg `json:"anterior"`
	Posterior MapCfg `json:"posterior"`
	Pachy     MapCfg `json:"pachy"`
	Epi       MapCfg `json:"epi"`
}

// Active: mindestens eine gemessene Karte ist eingeschaltet.
func (m MapsCfg) Active() bool {
	return m.Anterior.Enable || m.Posterior.Enable || m.Pachy.Enable || m.Epi.Enable
}

// ScreenCfg: korrelierter Zufalls-Phasenschirm (Tränenfilmaufriss, Stromatrübung/Haze).
type ScreenCfg struct {
	Enable   bool    `json:"enable"`
	RMSUm    float64 `json:"rmsUm"`    // RMS der Dicken- bzw. OPD-Schwankung (µm)
	CorrUm   float64 `json:"corrUm"`   // Korrelationslänge (µm)
	RadiusMm float64 `json:"radiusMm"` // betroffener Bereich
	Trans    float64 `json:"trans"`    // mittlere Amplitudentransmission (1 = klar)
	Seed     int64   `json:"seed"`
}

type GuttaeCfg struct {
	Enable   bool    `json:"enable"`
	Density  float64 `json:"density"` // pro mm²
	DiamUm   float64 `json:"diamUm"`
	HeightUm float64 `json:"heightUm"`
	RadiusMm float64 `json:"radiusMm"`
	Central  float64 `json:"central"` // 0..1 zentrale Häufung
	Seed     int64   `json:"seed"`
}

type FoldsCfg struct {
	Enable   bool    `json:"enable"`
	AmpUm    float64 `json:"ampUm"`
	PeriodUm float64 `json:"periodUm"`
	AxisDeg  float64 `json:"axisDeg"` // Verlaufsrichtung der Falten
	RadiusMm float64 `json:"radiusMm"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
}

type KPCfg struct {
	Type  string   `json:"type,omitempty"` // veraltet: "pk" | "dsaek" | "dmek" (jetzt Enable je Verfahren)
	PK    PKCfg    `json:"pk"`
	DSAEK DSAEKCfg `json:"dsaek"`
	DMEK  DMEKCfg  `json:"dmek"`
}

type PKCfg struct {
	Enable    bool    `json:"enable"`
	DiamMm    float64 `json:"diamMm"`
	AntRFlat  float64 `json:"antRFlat"`
	AntRSteep float64 `json:"antRSteep"`
	AntAxis   float64 `json:"antAxis"`
	AntQ      float64 `json:"antQ"`
	PostR     float64 `json:"postR"`
	DX        float64 `json:"dx"`
	DY        float64 `json:"dy"`
	StepUm    float64 `json:"stepUm"`   // Stufe am Transplantatrand
	ScarMm    float64 `json:"scarMm"`   // Breite der Übergangszone
	ScarHaze  float64 `json:"scarHaze"` // RMS-OPD der Narbe (µm)
}

type DSAEKCfg struct {
	Enable     bool    `json:"enable"`
	DiamMm     float64 `json:"diamMm"`
	CenterUm   float64 `json:"centerUm"`
	EdgeUm     float64 `json:"edgeUm"`
	HazeRMSUm  float64 `json:"hazeRmsUm"` // Interface-Trübung (OPD µm)
	HazeCorrUm float64 `json:"hazeCorrUm"`
	// Interface als Streuer: Anteil S (0..1) feinkörnig (≈20 µm) und grob (≈150 µm, Kleinwinkel/Schleier)
	ScatterFine   float64 `json:"scatterFine"`
	ScatterCoarse float64 `json:"scatterCoarse"`
	// Welligkeit des Interface (Wirts-Rückfläche, Mikrofalten); wirkt nur über einen Brechzahlsprung Δn
	IfIrregUm     float64 `json:"ifIrregUm"`     // RMS Höhe (µm)
	IfIrregCorrMm float64 `json:"ifIrregCorrMm"` // Korrelationslänge (mm)
	IfDn          float64 `json:"ifDn"`          // n(Transplantat) − n(Wirt), z. B. durch Hydratationsunterschied/Flüssigkeit im Interface
	// Unregelmäßigkeit der Transplantat-Rückfläche (Endothel/Kammerwasser, Δn ≈ 0,04) – wird geraytract
	PostIrregUm     float64 `json:"postIrregUm"`
	PostIrregCorrMm float64 `json:"postIrregCorrMm"`
	// Trübung des vorderen Wirtsstromas (z. B. nach langjährigem Ödem), Streuanteil S
	HostHazeS float64 `json:"hostHazeS"`
	// Dezentrierung des Lentikels (mm)
	DX   float64 `json:"dx"`
	DY   float64 `json:"dy"`
	Seed int64   `json:"seed"`
}

type DMEKCfg struct {
	Enable bool      `json:"enable"`
	DiamMm float64   `json:"diamMm"`
	Folds  FoldsCfg  `json:"folds"`
	Zander ZanderCfg `json:"zander"` // veraltet (wird ignoriert): die Ödemrückbildung bei Fuchs folgt immer Zander 2021
}

type LensCfg struct {
	Type     string      `json:"type"` // "navarro" | "grin" | "iol" | "aphakic"
	IOL      IOLCfg      `json:"iol"`
	ThickMm  float64     `json:"thickMm"` // Linsendicke (phak, Navarro), 0 = Modellwert
	NOffset  float64     `json:"nOffset"` // Korrektur des Linsenindex (Kalibrierung an Refraktion)
	Cataract CataractCfg `json:"cataract"`
	DX       float64     `json:"dx"` // Linsendezentrierung (phak)
	DY       float64     `json:"dy"`
}

// CataractCfg: Linsentrübungen der phaken Linse (Schweregrade 0..1, grob an LOCS III angelehnt).
type CataractCfg struct {
	Enable      bool    `json:"enable"`
	Nuclear     float64 `json:"nuclear"`     // Kernstreuung
	Brunescence float64 `json:"brunescence"` // Kernfärbung (Blauabsorption)
	Cortical    float64 `json:"cortical"`    // Rindenspeichen
	PSC         float64 `json:"psc"`         // hintere subkapsuläre Trübung
	Seed        int64   `json:"seed"`
}

// IOLCfg beschreibt eine Intraokularlinse (auch für Add-on/ICL verwendet).
type IOLCfg struct {
	PowerD     float64 `json:"powerD"`
	AutoPower  bool    `json:"autoPower"` // Stärke für Zielrefraktion berechnen
	TargetD    float64 `json:"targetD"`   // Zielrefraktion (Brillenebene)
	N          float64 `json:"n"`
	V          float64 `json:"v"`
	PositionMm float64 `json:"positionMm"` // Vorderscheitel hinter Hornhautscheitel
	ThickMm    float64 `json:"thickMm"`    // 0 = automatisch
	OpticMm    float64 `json:"opticMm"`
	ShapeFront float64 `json:"shapeFront"` // Anteil der Brechkraft auf der Vorderfläche (0.5 = bikonvex symm.)
	Z40Um      float64 `json:"z40Um"`      // asphärische Korrektur, Z(4,0) bei 6 mm (µm), negativ korrigiert Hornhaut-SA
	CylD       float64 `json:"cylD"`
	CylAxis    float64 `json:"cylAxis"`
	DX         float64 `json:"dx"`
	DY         float64 `json:"dy"`
	Design     string  `json:"design"` // monofocal|diff_bifocal|diff_trifocal|edof_diff|edof_sa|refr_zonal|refr_sector
	AddD       float64 `json:"addD"`   // Addition in der IOL-Ebene
	StepFrac   float64 `json:"stepFrac"`
	Apodize    bool    `json:"apodize"`
	ApodMm     float64 `json:"apodMm"` // Durchmesser des apodisierten diffraktiven Bereichs
	DesignNm   float64 `json:"designNm"`
	ZoneMm     float64 `json:"zoneMm"` // Breite/Durchmesser der zentralen Zone
	CenterNear bool    `json:"centerNear"`
	SectorDeg  float64 `json:"sectorDeg"`
	EdofZ40Um  float64 `json:"edofZ40Um"`
	EdofZ60Um  float64 `json:"edofZ60Um"`
	// aus IOLCon übernommen
	Model     string       `json:"model"`     // Hersteller und Name
	SAMode    string       `json:"saMode"`    // "" = Z40Um von Hand | "sphere" | "neutral" | "correcting"
	SACorrUm  float64      `json:"saCorrUm"`  // SA-Korrektur der Linse (µm, Hornhautebene 6 mm), bei "correcting"
	Const     IOLConstants `json:"const"`     // Formelkonstanten
	HaigisPos bool         `json:"haigisPos"` // Position aus Haigis-ELP (a0 + a1·ACD + a2·AL)
	// Abweichungen von der Planung (die Stärke wird weiter für die geplante Lage berechnet)
	RotationDeg  float64 `json:"rotationDeg"`  // Verdrehung gegenüber der geplanten Achse (°, gegen den Uhrzeigersinn positiv)
	Reversed     bool    `json:"reversed"`     // verkehrt herum implantiert (Vorder- und Rückfläche vertauscht)
	ReverseShift float64 `json:"reverseShift"` // dabei Vorverlagerung der Optik durch umgekehrte Haptikangulation (mm)
	// Bezug der Stärkenberechnung: "" = paraxial (achsnah), "zernike" = Refraktion aus der Wellenfront bei SolvePupilMm
	SolveMode    string  `json:"solveMode"`
	SolvePupilMm float64 `json:"solvePupilMm"`
}

type AddOnCfg struct {
	Enable bool   `json:"enable"`
	Kind   string `json:"kind"` // "sulcus" | "icl"
	IOL    IOLCfg `json:"iol"`
}

type PCOCfg struct {
	Enable   bool    `json:"enable"`
	Kind     string  `json:"kind"`     // "fibrosis" | "pearls"
	Severity float64 `json:"severity"` // 0..1
	CorrUm   float64 `json:"corrUm"`
	YAGMm    float64 `json:"yagMm"` // Durchmesser einer YAG-Kapsulotomie (0 = keine)
	Seed     int64   `json:"seed"`
}

type SpecCfg struct {
	Enable   bool    `json:"enable"`
	Sph      float64 `json:"sph"`
	Cyl      float64 `json:"cyl"`
	Axis     float64 `json:"axis"`
	VertexMm float64 `json:"vertexMm"`
	N        float64 `json:"n"`
	V        float64 `json:"v"`
	ThickMm  float64 `json:"thickMm"`
	BaseD    float64 `json:"baseD"` // Rückflächenbrechwert (dpt), typisch -6
	DX       float64 `json:"dx"`    // Dezentrierung (Prismenwirkung)
	DY       float64 `json:"dy"`
}

type CLCfg struct {
	Enable      bool    `json:"enable"`
	Type        string  `json:"type"` // "soft" | "rgp" | "scleral"
	Sph         float64 `json:"sph"`
	Cyl         float64 `json:"cyl"`
	Axis        float64 `json:"axis"`
	BaseCurveMm float64 `json:"baseCurveMm"`
	ClearanceUm float64 `json:"clearanceUm"`
	ThickUm     float64 `json:"thickUm"`
	N           float64 `json:"n"`
	V           float64 `json:"v"`
	DiamMm      float64 `json:"diamMm"`
}

type ViewCfg struct {
	PupilMm        float64 `json:"pupilMm"`     // Eintrittspupille (klinisch gemessen)
	ObjectDistM    float64 `json:"objectDistM"` // 0 = unendlich
	FieldXDeg      float64 `json:"fieldXDeg"`
	FieldYDeg      float64 `json:"fieldYDeg"`
	AccommodationD float64 `json:"accommodationD"` // nur Navarro
}

type SimCfg struct {
	GridN          int      `json:"gridN"`
	SampleArcmin   float64  `json:"sampleArcmin"`
	CoarseN        int      `json:"coarseN"`
	Spectral       string   `json:"spectral"` // "rgb" | "luminance" | "mono"
	MonoNm         float64  `json:"monoNm"`
	StilesCrawford bool     `json:"stilesCrawford"`
	Normalize      bool     `json:"normalize"`
	Retinal        bool     `json:"retinal"`    // Bild wie auf der Netzhaut (um 180° gedreht)
	RetinaSize     bool     `json:"retinaSize"` // Bildgröße wie auf der Netzhaut (Maßstab des emmetropen Standardauges)
	ShowFovea      bool     `json:"showFovea"`
	KeepTilt       bool     `json:"keepTilt"` // Prisma (Bildverschiebung) zeigen statt durch Fixation auszugleichen
	Glare          GlareCfg `json:"glare"`
}

// GlareCfg: Weitwinkel-Streulicht (Blendung, Halos um Lichtquellen). Physiologisch nach der allgemeinen
// CIE-Blendungsgleichung (Alter, Irispigmentierung), dazu das Streulicht der modellierten Befunde.
type GlareCfg struct {
	Enable  bool    `json:"enable"`
	AgeY    float64 `json:"ageY"`    // Alter (Jahre)
	Pigment float64 `json:"pigment"` // Irispigmentierung p: 0 dunkel, 0,5 braun, 1 blaugrün
}

type ImageCfg struct {
	Source      string    `json:"source"` // "landolt" | "upload" | "night"
	DataURL     string    `json:"dataUrl"`
	WidthArcmin float64   `json:"widthArcmin"`
	Rows        []float64 `json:"rows"`
	Contrast    float64   `json:"contrast"`
	Seed        int64     `json:"seed"`
}

// Default liefert ein emmetropes, phakes Standardauge (Navarro 1985, geschichtete Hornhaut).
func Default() Config {
	iol := IOLCfg{
		ReverseShift: 0.3, SolvePupilMm: 3.5,
		PowerD: 21, AutoPower: true, TargetD: 0, N: 1.554, V: 37, PositionMm: 4.6, OpticMm: 6.0,
		ShapeFront: 0.5, Z40Um: 0, Design: "monofocal", AddD: 3.25, StepFrac: 0.5, Apodize: false,
		ApodMm: 3.6, DesignNm: 550, ZoneMm: 2.1, SectorDeg: 160, EdofZ40Um: 0.2, EdofZ60Um: -0.12,
	}
	addon := iol
	addon.PowerD = 0
	addon.AutoPower = false
	addon.N = 1.46
	addon.V = 58
	addon.PositionMm = 3.9
	addon.OpticMm = 6.0
	addon.Design = "monofocal"
	addon.AddD = 3.5
	return Config{
		Eye: EyeCfg{AxialLength: 23.95, ACD: 0, RetinaR: -12, IrisPlane: 3.9,
			NAqueous: 1.3374, NVitreous: 1.336, VAqueous: 53.0, VVitreous: 53.0},
		Cornea: CorneaCfg{
			TearUm: 3, EpiUm: 53, CCTUm: 550, DMUm: 10, EndoUm: 4,
			NTear: 1.337, NEpi: 1.401, NStroma: 1.376, NDM: 1.38, NEndo: 1.373, VCornea: 56,
			AntRFlat: 7.72, AntRSteep: 7.72, AntAxis: 0, AntQ: -0.26,
			PostRFlat: 6.50, PostRSteep: 6.50, PostAxis: 0, PostQ: 0,
			Keratoconus: KCCfg{AntUm: 60, PostUm: 90, X: 0.3, Y: -0.8, SigmaMm: 1.0, EpiCompPct: 30},
			Fuchs:       FuchsCfg{Grade: 4, Seed: 13},
			Sicca:       SiccaCfg{Oxford: 3, TBUTs: 10, BlinkS: 3, Seed: 17},
			EBMD:        EBMDCfg{Grade: 2, Central: true, Seed: 23},
			Refractive: RefractiveCfg{Type: "lasik", SphD: -4, AutoAL: true, OZMm: 6.5, TZMm: 1.0, FlapUm: 110, EpiCompPct: 5,
				Striae: "", InterfaceHaze: 0, HazeGrade: 0, Seed: 31},
			CAIRS: CAIRSCfg{AutoAxis: true, AxisDeg: 270, ArcDeg: 160, InnerMm: 4, OuterMm: 6, ThickUm: 470, DepthUm: 250, EffectPct: 100,
				FrontPct: 1, BackPct: 10, CentralUm: 13.5, Seed: 41},
			Maps: MapsCfg{
				Anterior:  MapCfg{Kind: "elevation_bfs", Units: "um", BFSR: 7.8, Step: 0.1},
				Posterior: MapCfg{Kind: "elevation_bfs", Units: "um", BFSR: 6.4, Step: 0.1},
				Pachy:     MapCfg{Kind: "thickness", Units: "um", Step: 0.1},
				Epi:       MapCfg{Kind: "thickness", Units: "um", Step: 0.1},
			},
			TearBreakup: ScreenCfg{RMSUm: 0.3, CorrUm: 400, RadiusMm: 5, Trans: 1, Seed: 7},
			Guttae:      GuttaeCfg{Density: 400, DiamUm: 20, HeightUm: 5, RadiusMm: 3.5, Central: 0.6, Seed: 11},
			Folds:       FoldsCfg{AmpUm: 4, PeriodUm: 250, AxisDeg: 60, RadiusMm: 2.5},
			Haze:        ScreenCfg{RMSUm: 0.04, CorrUm: 15, RadiusMm: 4, Trans: 0.95, Seed: 13},
		},
		Keratoplasty: KPCfg{
			PK:    PKCfg{DiamMm: 7.5, AntRFlat: 7.9, AntRSteep: 7.2, AntAxis: 20, AntQ: 0, PostR: 6.6, StepUm: 15, ScarMm: 0.3, ScarHaze: 0.3},
			DSAEK: DSAEKCfg{DiamMm: 8.5, CenterUm: 100, EdgeUm: 180, HazeRMSUm: 0.05, HazeCorrUm: 20, IfIrregCorrMm: 0.4, IfDn: 0.005, PostIrregCorrMm: 0.5, Seed: 7},
			DMEK:  DMEKCfg{DiamMm: 8.0, Folds: FoldsCfg{Enable: false, AmpUm: 3, PeriodUm: 300, AxisDeg: 100, RadiusMm: 2.0}},
		},
		Lens:       LensCfg{Type: "navarro", IOL: iol, Cataract: CataractCfg{Nuclear: 0.4, Brunescence: 0.3, Cortical: 0, PSC: 0, Seed: 21}},
		AddOn:      AddOnCfg{Enable: false, Kind: "sulcus", IOL: addon},
		PCO:        PCOCfg{Kind: "fibrosis", Severity: 0.4, CorrUm: 40, YAGMm: 0, Seed: 3},
		Spectacles: SpecCfg{Sph: 0, Cyl: 0, Axis: 0, VertexMm: 12, N: 1.5, V: 58, ThickMm: 2.0, BaseD: -6},
		Contact:    CLCfg{Type: "rgp", BaseCurveMm: 7.7, ClearanceUm: 10, ThickUm: 150, N: 1.45, V: 50, DiamMm: 9.5},
		View:       ViewCfg{PupilMm: 4, ObjectDistM: 0},
		Sim: SimCfg{Glare: GlareCfg{Enable: true, AgeY: 40, Pigment: 0.5}, GridN: 512, SampleArcmin: 0.15, CoarseN: 128, Spectral: "luminance", MonoNm: 555,
			StilesCrawford: true, Normalize: true},
		Image: ImageCfg{Source: "landolt", WidthArcmin: 60, Rows: []float64{0.2, 0.32, 0.5, 0.63, 0.8, 1.0, 1.25, 1.6, 2.0}, Contrast: 1, Seed: 1},
	}
}

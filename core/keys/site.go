package keys

const (
	Aux                   = "aux"
	AuxPower              = "auxPower"
	Circuits              = "circuits"
	Consumers             = "consumers"
	Country               = "country"
	Currency              = "currency"
	Ext                   = "ext"
	GreenShareHome        = "greenShareHome"
	GreenShareLoadpoints  = "greenShareLoadpoints"
	GridConfigured        = "gridConfigured"
	GridConnection        = "gridConnection"
	Grid                  = "grid"
	HistoryUpdated        = "historyUpdated"
	HomePower             = "homePower"
	PrioritySoc           = "prioritySoc"
	Pv                    = "pv"
	PvEnergy              = "pvEnergy"
	PvPower               = "pvPower"
	ResidualPower         = "residualPower"
	SiteTitle             = "siteTitle"
	SmartCostType         = "smartCostType"
	Statistics            = "statistics"
	Forecast              = "forecast"
	TariffCo2             = "tariffCo2"
	TariffCo2Home         = "tariffCo2Home"
	TariffCo2Loadpoints   = "tariffCo2Loadpoints"
	TariffFeedIn          = "tariffFeedIn"
	TariffGrid            = "tariffGrid"
	TariffPriceHome       = "tariffPriceHome"
	TariffPriceLoadpoints = "tariffPriceLoadpoints"
	TariffSolar           = "tariffSolar"
	TariffTemperature     = "tariffTemperature"
	Vehicles              = "vehicles"
	Voltage               = "voltage"

	// meters
	GridMeter      = "gridMeter"
	PvMeters       = "pvMeters"
	BatteryMeters  = "batteryMeters"
	ExtMeters      = "extMeters"
	AuxMeters      = "auxMeters"
	ConsumerMeters = "consumerMeters"

	// curtailment devices
	Curtailers = "curtailers"

	// battery settings
	BatteryDischargeControl    = "batteryDischargeControl"
	BatteryGridChargeLimit     = "batteryGridChargeLimit"
	BatteryGridChargeActive    = "batteryGridChargeActive"
	BatteryGridDischargeLimit  = "batteryGridDischargeLimit"
	BatteryGridDischargeActive = "batteryGridDischargeActive"
	BatteryGridDischarge       = "batteryGridDischarge"
	BufferSoc                  = "bufferSoc"
	BufferStartSoc             = "bufferStartSoc"

	// grid settings
	GridExportLimit  = "gridExportLimit"
	GridPeak         = "gridPeak"
	GridPeakDays     = "gridPeakDays"
	GridPeakBaseline = "gridPeakBaseline"

	// capacity tariff
	Capacity       = "capacity"       // capacity state
	CapacityMode   = "capacityMode"   // off, shadow, on
	CapacityFloor  = "capacityFloor"  // W
	CapacityMargin = "capacityMargin" // W

	CapacityCooking        = "capacityCooking"        // cooking window on
	CapacityCookingWeekday = "capacityCookingWeekday" // HH:MM-HH:MM, comma separated
	CapacityCookingWeekend = "capacityCookingWeekend" // HH:MM-HH:MM, comma separated

	// capacity tariff battery control
	CapacityBattery       = "capacityBattery"       // battery control state
	CapacityBatteryMode   = "capacityBatteryMode"   // off, shadow, on
	CapacityReserveMode   = "capacityReserveMode"   // dynamic, fixed
	CapacityGridCharge    = "capacityGridCharge"    // grid charging on forecast
	CapacityBatteryPowers = "capacityBatteryPowers" // W per battery, JSON object by name

	// forecast settings
	SolarAdjusted     = "solarAdjusted"
	ProfilePercentile = "profilePercentile"
	MetricsDailyTZ    = "metricsDailyTZ" // time zone of the daily energy rollup

	// metrics
	MetricsFillVersion = "metricsFillVersion"

	// optimizer
	OptimizerChargingStrategy   = "optimizerChargingStrategy"
	OptimizerChargingStrategies = "optimizerChargingStrategies"
	OptimizerRiskProfile        = "optimizerRiskProfile"

	// battery status
	Battery     = "battery"
	BatteryMode = "batteryMode"

	// external battery control
	BatteryModeExternal = "batteryModeExternal"

	// smart charging
	SmartCostAvailable           = "smartCostAvailable"           // smart cost available
	SmartFeedInPriorityAvailable = "smartFeedInPriorityAvailable" // smart feed-in priority available
)

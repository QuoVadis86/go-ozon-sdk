package premium

// These analytics values remain available for source compatibility. They are
// absent from the current Swagger description; runtime support is unverified.
const (
	DimensionBrand           Dimension = "brand"
	DimensionCategory1       Dimension = "category1"
	DimensionCategory2       Dimension = "category2"
	DimensionDescriptionType Dimension = "descriptionType"
	DimensionModelID         Dimension = "modelID"
	DimensionYear            Dimension = "year"
	MetricsCancellations     Metrics   = "cancellations"
	MetricsConvTocart        Metrics   = "conv_tocart"
	MetricsConvTocartPdp     Metrics   = "conv_tocart_pdp"
	MetricsConvTocartSearch  Metrics   = "conv_tocart_search"
	MetricsDeliveredUnits    Metrics   = "delivered_units"
	MetricsHitsTocart        Metrics   = "hits_tocart"
	MetricsHitsTocartPdp     Metrics   = "hits_tocart_pdp"
	MetricsHitsTocartSearch  Metrics   = "hits_tocart_search"
	MetricsHitsView          Metrics   = "hits_view"
	MetricsHitsViewPdp       Metrics   = "hits_view_pdp"
	MetricsHitsViewSearch    Metrics   = "hits_view_search"
	MetricsPositionCategory  Metrics   = "position_category"
	MetricsReturns           Metrics   = "returns"
	MetricsSessionView       Metrics   = "session_view"
	MetricsSessionViewPdp    Metrics   = "session_view_pdp"
	MetricsSessionViewSearch Metrics   = "session_view_search"
	MetricsUnknownMetric     Metrics   = "unknown_metric"
)

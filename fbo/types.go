package fbo

// 生成错误： - `ERROR_REASON_UNSPECIFIED` ——未定义； - `INVALID_COMPANY` ——公司无效； - `FILE_NOT_FOUND` ——文件未找到； - `GENERATE_TIMEOUT_RE...
type FbpCheckActStateResponseErrorReason string

const (
	FbpCheckActStateResponseErrorReasonErrorReasonUnspecified FbpCheckActStateResponseErrorReason = "ERROR_REASON_UNSPECIFIED"
	FbpCheckActStateResponseErrorReasonInvalidCompany         FbpCheckActStateResponseErrorReason = "INVALID_COMPANY"
	FbpCheckActStateResponseErrorReasonFileNOTFound           FbpCheckActStateResponseErrorReason = "FILE_NOT_FOUND"
	FbpCheckActStateResponseErrorReasonGenerateTimeoutReached FbpCheckActStateResponseErrorReason = "GENERATE_TIMEOUT_REACHED"
	FbpCheckActStateResponseErrorReasonGenerationError        FbpCheckActStateResponseErrorReason = "GENERATION_ERROR"
)

// 生成状态： - `STATUS_UNSPECIFIED` ——未定义； - `NOT_EXIST` ——不存在； - `PROCESSING` ——处理中； - `EXIST` ——已完成； - `ERROR` ——错误。
type V1FbpCheckActStateResponseStatus string

const (
	V1FbpCheckActStateResponseStatusStatusUnspecified V1FbpCheckActStateResponseStatus = "STATUS_UNSPECIFIED"
	V1FbpCheckActStateResponseStatusNOTExist          V1FbpCheckActStateResponseStatus = "NOT_EXIST"
	V1FbpCheckActStateResponseStatusProcessing        V1FbpCheckActStateResponseStatus = "PROCESSING"
	V1FbpCheckActStateResponseStatusExist             V1FbpCheckActStateResponseStatus = "EXIST"
	V1FbpCheckActStateResponseStatusError             V1FbpCheckActStateResponseStatus = "ERROR"
)

type V1FbpCheckActStateResponse struct {
	CdnURL string                              `json:"cdn_url"` // 验收证明书链接。
	Error  FbpCheckActStateResponseErrorReason `json:"error"`
	Status V1FbpCheckActStateResponseStatus    `json:"status"`
}

type PostingV1PostingFbpListResponsePostingsFinancialDataProductsActions struct {
	DiscountPercent float64 `json:"discount_percent"` // 折扣百分比。
	DiscountValue   float64 `json:"discount_value"`   // 折扣金额。
	IsFromSeller    bool    `json:"is_from_seller"`   // `true`，表示促销活动由卖家创建。
	Description     string  `json:"description"`      // 促销活动名称。
	ActionID        string  `json:"action_id"`        // 促销活动标识符。
	DateFrom        string  `json:"date_from"`        // 促销活动开始日期。
	DateTo          string  `json:"date_to"`          // 促销活动结束日期。
}

type PostingV1PostingFbpListResponsePostingsFinancialDataProducts struct {
	Price                   float64                                                                      `json:"price"`                     // 计入促销活动后的商品价格，不包括由Ozon承担费用的促销活动。
	ProductID               int64                                                                        `json:"product_id"`                // Ozon系统中的商品标识符，即SKU。
	Quantity                int64                                                                        `json:"quantity"`                  // 商品数量。
	TotalDiscountPercent    float64                                                                      `json:"total_discount_percent"`    // 折扣百分比。
	TotalDiscountValue      float64                                                                      `json:"total_discount_value"`      // 折扣金额。
	Actions                 []PostingV1PostingFbpListResponsePostingsFinancialDataProductsActions        `json:"actions"`                   // 促销活动列表。
	CommissionsCurrencyCode string                                                                       `json:"commissions_currency_code"` // 佣金货币代码。
	OldPrice                float64                                                                      `json:"old_price"`                 // 折扣前的价格。商品卡上会以划线价显示。
	PostingCommission       PostingV1PostingFbpListResponsePostingsFinancialDataProductsCommission       `json:"posting_commission"`
	ReturnCommission        PostingV1PostingFbpListResponsePostingsFinancialDataProductsReturnCommission `json:"return_commission"`
}

// 生成状态： - `STATE_TYPE_UNSPECIFIED` ——未定义； - `IN_PROGRESS` ——进行中； - `FINISHED` ——成功完成； - `FAILED` ——错误。
type FbpCheckConsignmentNoteStateResponseStateType string

const (
	FbpCheckConsignmentNoteStateResponseStateTypeStateTypeUnspecified FbpCheckConsignmentNoteStateResponseStateType = "STATE_TYPE_UNSPECIFIED"
	FbpCheckConsignmentNoteStateResponseStateTypeINProgress           FbpCheckConsignmentNoteStateResponseStateType = "IN_PROGRESS"
	FbpCheckConsignmentNoteStateResponseStateTypeFinished             FbpCheckConsignmentNoteStateResponseStateType = "FINISHED"
	FbpCheckConsignmentNoteStateResponseStateTypeFailed               FbpCheckConsignmentNoteStateResponseStateType = "FAILED"
)

type V1FbpCheckConsignmentNoteStateResponse struct {
	ErrorMessage string                                        `json:"error_message"` // 错误描述。
	LabelURL     string                                        `json:"label_url"`     // 交货标签链接。
	State        FbpCheckConsignmentNoteStateResponseStateType `json:"state"`
}

// 地址详情。
type FbpWarehouseListResponseAddressDetailing struct {
	Zipcode string `json:"zipcode"` // 邮政编码。
	City    string `json:"city"`    // 城市。
	Country string `json:"country"` // 国家。
	House   string `json:"house"`   // 门牌号。
	Region  string `json:"region"`  // 地区。
	Street  string `json:"street"`  // 街道。
}

type V1FbpDraftDirectGetTimeslotResponseTimeslot struct {
	TimeslotEnd   string `json:"timeslot_end"`   // 时间段结束日期。
	TimeslotStart string `json:"timeslot_start"` // 时间段开始日期。
}

// 星期： - `DAY_OF_WEEK_UNSPECIFIED`——未指定； - `MONDAY`——星期一； - `TUESDAY`——星期二； - `WEDNESDAY`——星期三； - `THURSDAY`——星期四； - `FRIDA...
type V1DayOfWeek string

const (
	V1DayOfWeekDAYOFWeekUnspecified V1DayOfWeek = "DAY_OF_WEEK_UNSPECIFIED"
	V1DayOfWeekMonday               V1DayOfWeek = "MONDAY"
	V1DayOfWeekTuesday              V1DayOfWeek = "TUESDAY"
	V1DayOfWeekWednesday            V1DayOfWeek = "WEDNESDAY"
	V1DayOfWeekThursday             V1DayOfWeek = "THURSDAY"
	V1DayOfWeekFriday               V1DayOfWeek = "FRIDAY"
	V1DayOfWeekSaturday             V1DayOfWeek = "SATURDAY"
	V1DayOfWeekSunday               V1DayOfWeek = "SUNDAY"
)

// 休息时间。
type V1FbpDraftDropOffPointTimetableResponseCalendarCalendarItemTimeslotWithTime struct {
	TimeslotEnd   string `json:"timeslot_end"`   // 时间段结束时间。
	TimeslotStart string `json:"timeslot_start"` // 时间段开始时间。
}

// 营业时间。
type V1FbpDraftDropOffPointTimetableResponseCalendarCalendarItemTimeslotWithTimeOpening struct {
	TimeslotStart string `json:"timeslot_start"` // 时间段开始时间。
	TimeslotEnd   string `json:"timeslot_end"`   // 时间段结束时间。
}

// 营业时间表。
type V1FbpDraftDropOffPointTimetableResponseCalendarCalendarItem struct {
	OpeningHours V1FbpDraftDropOffPointTimetableResponseCalendarCalendarItemTimeslotWithTimeOpening `json:"opening_hours"`
	BreakHours   V1FbpDraftDropOffPointTimetableResponseCalendarCalendarItemTimeslotWithTime        `json:"break_hours"`
	IsHoliday    bool                                                                               `json:"is_holiday"` // `true`，表示节假日。
}

type V1FbpDraftDropOffPointTimetableResponseCalendar struct {
	CalendarItem V1FbpDraftDropOffPointTimetableResponseCalendarCalendarItem `json:"calendar_item"`
	DayOfWeek    V1DayOfWeek                                                 `json:"day_of_week"`
}

type V1FbpDraftDropOffPointTimetableResponse struct {
	Calendar []V1FbpDraftDropOffPointTimetableResponseCalendar `json:"calendar"` // 接收点的营业时间表。
}

// 时间段。
type V1fbpTimeslot struct {
	TimeslotEnd   string `json:"timeslot_end"`   // 时间段结束时间（UTC）。
	TimeslotStart string `json:"timeslot_start"` // 时间段开始时间（UTC）。
}

// 取货点详情。
type V1DeliveryDetailsPickUpDetails struct {
	SenderName  string `json:"sender_name"`  // 发件人姓名。
	SenderPhone string `json:"sender_phone"` // 发件人电话号码。
	Address     string `json:"address"`      // 地址。
	Comment     string `json:"comment"`      // 备注。
	Date        string `json:"date"`         // 送货日期。
}

type V1OrderValidationErrorErrorType string

const (
	V1OrderValidationErrorErrorTypeErrorTypeUnspecified                                 V1OrderValidationErrorErrorType = "ERROR_TYPE_UNSPECIFIED"
	V1OrderValidationErrorErrorTypeDeliveryDriverNameLengthMaximumReached               V1OrderValidationErrorErrorType = "DELIVERY_DRIVER_NAME_LENGTH_MAXIMUM_REACHED"
	V1OrderValidationErrorErrorTypeDeliveryVehicleGenreLengthMaximumReached             V1OrderValidationErrorErrorType = "DELIVERY_VEHICLE_GENRE_LENGTH_MAXIMUM_REACHED"
	V1OrderValidationErrorErrorTypeDeliveryVehicleRegistrationPlateLengthMaximumReached V1OrderValidationErrorErrorType = "DELIVERY_VEHICLE_REGISTRATION_PLATE_LENGTH_MAXIMUM_REACHED"
	V1OrderValidationErrorErrorTypeDeliveryTPLNameLengthMaximumReached                  V1OrderValidationErrorErrorType = "DELIVERY_TPL_NAME_LENGTH_MAXIMUM_REACHED"
	V1OrderValidationErrorErrorTypeDeliveryTrackingNumberLengthMaximumReached           V1OrderValidationErrorErrorType = "DELIVERY_TRACKING_NUMBER_LENGTH_MAXIMUM_REACHED"
	V1OrderValidationErrorErrorTypeDeliveryDriverNameEmpty                              V1OrderValidationErrorErrorType = "DELIVERY_DRIVER_NAME_EMPTY"
	V1OrderValidationErrorErrorTypeDeliveryVehicleGenreEmpty                            V1OrderValidationErrorErrorType = "DELIVERY_VEHICLE_GENRE_EMPTY"
	V1OrderValidationErrorErrorTypeDeliveryVehicleRegistrationPlateEmpty                V1OrderValidationErrorErrorType = "DELIVERY_VEHICLE_REGISTRATION_PLATE_EMPTY"
	V1OrderValidationErrorErrorTypeDeliveryTPLNameEmpty                                 V1OrderValidationErrorErrorType = "DELIVERY_TPL_NAME_EMPTY"
	V1OrderValidationErrorErrorTypeDeliveryTrackingNumberEmpty                          V1OrderValidationErrorErrorType = "DELIVERY_TRACKING_NUMBER_EMPTY"
	V1OrderValidationErrorErrorTypeDeliveryBYSellerEmpty                                V1OrderValidationErrorErrorType = "DELIVERY_BY_SELLER_EMPTY"
	V1OrderValidationErrorErrorTypeDeliveryBYTPLEmpty                                   V1OrderValidationErrorErrorType = "DELIVERY_BY_TPL_EMPTY"
	V1OrderValidationErrorErrorTypeReceiveDateNOTSET                                    V1OrderValidationErrorErrorType = "RECEIVE_DATE_NOT_SET"
	V1OrderValidationErrorErrorTypeSupplyTypeNOTSupported                               V1OrderValidationErrorErrorType = "SUPPLY_TYPE_NOT_SUPPORTED"
	V1OrderValidationErrorErrorTypeInvalidBusinessFlow                                  V1OrderValidationErrorErrorType = "INVALID_BUSINESS_FLOW"
	V1OrderValidationErrorErrorTypeOrderLocked                                          V1OrderValidationErrorErrorType = "ORDER_LOCKED"
	V1OrderValidationErrorErrorTypeInvalidTimeslot                                      V1OrderValidationErrorErrorType = "INVALID_TIMESLOT"
	V1OrderValidationErrorErrorTypeDropOFFDetailsEmpty                                  V1OrderValidationErrorErrorType = "DROP_OFF_DETAILS_EMPTY"
	V1OrderValidationErrorErrorTypePickUPAddressISEmpty                                 V1OrderValidationErrorErrorType = "PICK_UP_ADDRESS_IS_EMPTY"
	V1OrderValidationErrorErrorTypePickUPSenderNameISEmpty                              V1OrderValidationErrorErrorType = "PICK_UP_SENDER_NAME_IS_EMPTY"
	V1OrderValidationErrorErrorTypePickUPSenderPhoneISEmpty                             V1OrderValidationErrorErrorType = "PICK_UP_SENDER_PHONE_IS_EMPTY"
	V1OrderValidationErrorErrorTypePickUPAddressISTOOLarge                              V1OrderValidationErrorErrorType = "PICK_UP_ADDRESS_IS_TOO_LARGE"
	V1OrderValidationErrorErrorTypePickUPSenderNameISTOOLarge                           V1OrderValidationErrorErrorType = "PICK_UP_SENDER_NAME_IS_TOO_LARGE"
	V1OrderValidationErrorErrorTypePickUPSenderPhoneISTOOLarge                          V1OrderValidationErrorErrorType = "PICK_UP_SENDER_PHONE_IS_TOO_LARGE"
	V1OrderValidationErrorErrorTypePickUPCommentISTOOLarge                              V1OrderValidationErrorErrorType = "PICK_UP_COMMENT_IS_TOO_LARGE"
	V1OrderValidationErrorErrorTypePickUPDetailsEmpty                                   V1OrderValidationErrorErrorType = "PICK_UP_DETAILS_EMPTY"
	V1OrderValidationErrorErrorTypeDropOFFAddressNOTSET                                 V1OrderValidationErrorErrorType = "DROP_OFF_ADDRESS_NOT_SET"
	V1OrderValidationErrorErrorTypeInvalidState                                         V1OrderValidationErrorErrorType = "INVALID_STATE"
)

// 错误信息。
// OrderErrors values
type OrderErrors string

const (
	OrderErrorsErrorTypeUnspecified                                 OrderErrors = "ERROR_TYPE_UNSPECIFIED"                                     // 未定义；
	OrderErrorsDeliveryDriverNameLengthMaximumReached               OrderErrors = "DELIVERY_DRIVER_NAME_LENGTH_MAXIMUM_REACHED"                // 司机姓名长度超限；
	OrderErrorsDeliveryVehicleGenreLengthMaximumReached             OrderErrors = "DELIVERY_VEHICLE_GENRE_LENGTH_MAXIMUM_REACHED"              // 车辆类型长度超限；
	OrderErrorsDeliveryVehicleRegistrationPlateLengthMaximumReached OrderErrors = "DELIVERY_VEHICLE_REGISTRATION_PLATE_LENGTH_MAXIMUM_REACHED" // 车牌号长度超限；
	OrderErrorsDeliveryTPLNameLengthMaximumReached                  OrderErrors = "DELIVERY_TPL_NAME_LENGTH_MAXIMUM_REACHED"                   // 第三方承运人名称长度超限；
	OrderErrorsDeliveryTrackingNumberLengthMaximumReached           OrderErrors = "DELIVERY_TRACKING_NUMBER_LENGTH_MAXIMUM_REACHED"            // 运单号长度超限；
	OrderErrorsDeliveryDriverNameEmpty                              OrderErrors = "DELIVERY_DRIVER_NAME_EMPTY"                                 // 未填写司机姓名；
	OrderErrorsDeliveryVehicleGenreEmpty                            OrderErrors = "DELIVERY_VEHICLE_GENRE_EMPTY"                               // 未填写车辆类型；
	OrderErrorsDeliveryVehicleRegistrationPlateEmpty                OrderErrors = "DELIVERY_VEHICLE_REGISTRATION_PLATE_EMPTY"                  // 未填写车牌号；
	OrderErrorsDeliveryTPLNameEmpty                                 OrderErrors = "DELIVERY_TPL_NAME_EMPTY"                                    // 未填写第三方承运人名称；
	OrderErrorsDeliveryTrackingNumberEmpty                          OrderErrors = "DELIVERY_TRACKING_NUMBER_EMPTY"                             // 未填写运单号；
	OrderErrorsDeliveryBYSellerEmpty                                OrderErrors = "DELIVERY_BY_SELLER_EMPTY"                                   // 未填写卖家自配送信息；
	OrderErrorsDeliveryBYTPLEmpty                                   OrderErrors = "DELIVERY_BY_TPL_EMPTY"                                      // 未填写第三方承运商配送信息；
	OrderErrorsReceiveDateNOTSET                                    OrderErrors = "RECEIVE_DATE_NOT_SET"                                       // 未指定收货日期；
	OrderErrorsSupplyTypeNOTSupported                               OrderErrors = "SUPPLY_TYPE_NOT_SUPPORTED"                                  // 不支持该交货类型；
	OrderErrorsInvalidBusinessFlow                                  OrderErrors = "INVALID_BUSINESS_FLOW"                                      // 业务流程无效；
	OrderErrorsOrderLocked                                          OrderErrors = "ORDER_LOCKED"                                               // 交货已被锁定；
	OrderErrorsInvalidTimeslot                                      OrderErrors = "INVALID_TIMESLOT"                                           // 时间段无效；
	OrderErrorsDropOFFDetailsEmpty                                  OrderErrors = "DROP_OFF_DETAILS_EMPTY"                                     // 未填写送至接收点的发运信息；
	OrderErrorsPickUPAddressISEmpty                                 OrderErrors = "PICK_UP_ADDRESS_IS_EMPTY"                                   // 未 填写 快递员 发运 地址；
	OrderErrorsPickUPSenderNameISEmpty                              OrderErrors = "PICK_UP_SENDER_NAME_IS_EMPTY"                               // 未填写发件人姓名；
	OrderErrorsPickUPSenderPhoneISEmpty                             OrderErrors = "PICK_UP_SENDER_PHONE_IS_EMPTY"                              // 未填写发件人电话；
	OrderErrorsPickUPAddressISTOOLarge                              OrderErrors = "PICK_UP_ADDRESS_IS_TOO_LARGE"                               // 快递员发运地址超出长度限制；
	OrderErrorsPickUPSenderNameISTOOLarge                           OrderErrors = "PICK_UP_SENDER_NAME_IS_TOO_LARGE"                           // 发件人姓名超出长度限制；
	OrderErrorsPickUPSenderPhoneISTOOLarge                          OrderErrors = "PICK_UP_SENDER_PHONE_IS_TOO_LARGE"                          // 发件人电话超出长度限制；
	OrderErrorsPickUPCommentISTOOLarge                              OrderErrors = "PICK_UP_COMMENT_IS_TOO_LARGE"                               // 给快递员的备注超出长度限制；
	OrderErrorsPickUPDetailsEmpty                                   OrderErrors = "PICK_UP_DETAILS_EMPTY"                                      // 未填写快递员发运的信息；
	OrderErrorsDropOFFAddressNOTSET                                 OrderErrors = "DROP_OFF_ADDRESS_NOT_SET"                                   // 未指定接收点地址；
	OrderErrorsInvalidState                                         OrderErrors = "INVALID_STATE"                                              // 状态无效
)

type V1OrderValidationError struct {
	OrderErrors []V1OrderValidationErrorErrorType `json:"order_errors"` // 错误类型： - `ERROR_TYPE_UNSPECIFIED`——未定义； - `DELIVERY_DRIVER_NAME_LENGTH_MAXIMUM_REACHED`——司机姓名长度超限； - `DELIVERY_VEHICLE_GE...
}

type V1FbpOrderPickUpCancelResponse struct {
	Error      V1OrderValidationError `json:"error"`
	IsError    bool                   `json:"is_error"`    // `true`，前提是有错误。
	RowVersion int64                  `json:"row_version"` // 草稿的当前版本标识符。
}

// Detali doctavki.
type V1FbpDraftPickupDlvEditRequestDeliveryDetails struct {
	Address     string `json:"address"`      // 地址。
	Comment     string `json:"comment"`      // 备注。
	Date        string `json:"date"`         // 送货日期。
	SenderName  string `json:"sender_name"`  // 发件人姓名。
	SenderPhone string `json:"sender_phone"` // 发件人电话号码。
}

type FbpCreateActResponseCreateActErrorReason string

const (
	FbpCreateActResponseCreateActErrorReasonCreateACTErrorReasonUnspecified FbpCreateActResponseCreateActErrorReason = "CREATE_ACT_ERROR_REASON_UNSPECIFIED"
	FbpCreateActResponseCreateActErrorReasonInvalidOrderType                FbpCreateActResponseCreateActErrorReason = "INVALID_ORDER_TYPE"
)

type V1FbpDraftDirectProductValidateRequestSkuItem struct {
	Count int64 `json:"count"` // 交货商品数量。
	SKU   int64 `json:"sku"`   // 商品标识符（SKU）。
}

// 配送详细信息。
type V1FbpDraftDirectCreateRequestDirectDetails struct {
	TimeslotStart string `json:"timeslot_start"` // 配送时间段开始。
}

type V1FbpOrderDropOffTimetableRequest struct {
	DropOffPointID int64  `json:"drop_off_point_id"` // 揽收点标识符。
	ProvinceUuid   string `json:"province_uuid"`     // 省份唯一标识符。
	WarehouseID    int64  `json:"warehouse_id"`      // 仓库标识符。
}

// 揽收点详情。
type DetailsDropOffPointDetails struct {
	ID           int64         `json:"id"`            // 揽收点标识符。
	ProvinceUuid string        `json:"province_uuid"` // 区域唯一标识符。
	Timeslot     V1fbpTimeslot `json:"timeslot"`
}

// 交货类型： - `SUPPLY_TYPE_UNSPECIFIED`：未指定； - `DIRECT_BY_SELLER`：卖家自行送货到仓库； - `DIRECT_BY_TPL`：第三方物流公司送货到仓库； - `DROP_OFF`：送货到揽...
type DetailsSupplyType string

const (
	DetailsSupplyTypeSupplyTypeUnspecified DetailsSupplyType = "SUPPLY_TYPE_UNSPECIFIED"
	DetailsSupplyTypeDirectBYSeller        DetailsSupplyType = "DIRECT_BY_SELLER"
	DetailsSupplyTypeDirectBYTPL           DetailsSupplyType = "DIRECT_BY_TPL"
	DetailsSupplyTypeDropOFF               DetailsSupplyType = "DROP_OFF"
	DetailsSupplyTypePickUP                DetailsSupplyType = "PICK_UP"
)

// 第三方物流公司配送详情。
type DirectDetailsByTplDetails struct {
	TrackingNumber       string `json:"tracking_number"`        // 货件跟踪号码。
	TransportCompanyName string `json:"transport_company_name"` // 物流公司名称。
}

// 交货时间段详情。
type DirectDetailsTimeslotDetails struct {
	Timeslot              V1fbpTimeslot `json:"timeslot"`
	TimeslotReservationID string        `json:"timeslot_reservation_id"` // 交货时间段预定标识符。
}

// 卖家自配送详情。
type DirectDetailsBySellerDetails struct {
	DriverName                string `json:"driver_name"`                 // 司机姓名。
	VehicleRegistrationNumber string `json:"vehicle_registration_number"` // 车牌号码。
	VehicleType               string `json:"vehicle_type"`                // 运输工具类型。
}

// 卖家配送详情。
type V1DeliveryDetailsDirectDetails struct {
	BySellerDetails DirectDetailsBySellerDetails `json:"by_seller_details"`
	ByTPLDetails    DirectDetailsByTplDetails    `json:"by_tpl_details"`
	TimeslotDetails DirectDetailsTimeslotDetails `json:"timeslot_details"`
}

// 配送详情。
type Fbpv1DeliveryDetails struct {
	SupplyType    DetailsSupplyType              `json:"supply_type"`
	DirectDetails V1DeliveryDetailsDirectDetails `json:"direct_details"`
	DropOffPoint  DetailsDropOffPointDetails     `json:"drop_off_point"`
	PickupDetails V1DeliveryDetailsPickUpDetails `json:"pickup_details"`
}

// 订单状态： - `ORDER_STATUS_UNSPECIFIED`——未指定； - `READY_TO_SUPPLY`——准备发运； - `FILLING_DELIVERY_DETAILS`——填写交货数据； - `COURIER_ASS...
type V1OrderStatus string

const (
	V1OrderStatusOrderStatusUnspecified       V1OrderStatus = "ORDER_STATUS_UNSPECIFIED"
	V1OrderStatusReadyTOSupply                V1OrderStatus = "READY_TO_SUPPLY"
	V1OrderStatusFillingDeliveryDetails       V1OrderStatus = "FILLING_DELIVERY_DETAILS"
	V1OrderStatusCourierAssigned              V1OrderStatus = "COURIER_ASSIGNED"
	V1OrderStatusCourierPickedUP              V1OrderStatus = "COURIER_PICKED_UP"
	V1OrderStatusAcceptanceATDropOFFPoint     V1OrderStatus = "ACCEPTANCE_AT_DROP_OFF_POINT"
	V1OrderStatusINTransitTOStorageWarehouse  V1OrderStatus = "IN_TRANSIT_TO_STORAGE_WAREHOUSE"
	V1OrderStatusAcceptanceATStorageWarehouse V1OrderStatus = "ACCEPTANCE_AT_STORAGE_WAREHOUSE"
	V1OrderStatusCancelled                    V1OrderStatus = "CANCELLED"
)

type V1OrderAttentionType string

const (
	V1OrderAttentionTypeOrderAttentionTypeUnspecified V1OrderAttentionType = "ORDER_ATTENTION_TYPE_UNSPECIFIED"
	V1OrderAttentionTypeOLD                           V1OrderAttentionType = "OLD"
	V1OrderAttentionTypeTimeSlotExpired               V1OrderAttentionType = "TIME_SLOT_EXPIRED"
)

// 取消错误代码： - `CODE_UNSPECIFIED`——未指定； - `NO_RESPONSE_FROM_3PF`——取消申请未确认，未收到第三方响应； - `ACCEPTANCE_ALREADY_STARTED`——取消申请未确认，已...
type CancellationErrorCode string

const (
	CancellationErrorCodeCodeUnspecified          CancellationErrorCode = "CODE_UNSPECIFIED"
	CancellationErrorCodeNOResponseFrom3PF        CancellationErrorCode = "NO_RESPONSE_FROM_3PF"
	CancellationErrorCodeAcceptanceAlreadyStarted CancellationErrorCode = "ACCEPTANCE_ALREADY_STARTED"
)

// 取消错误。
type CancellationStateCancellationError struct {
	ErrorCode CancellationErrorCode `json:"error_code"`
	Message   string                `json:"message"` // 错误描述。
}

// 错误状态： - `STATUS_UNSPECIFIED`——未指定； - `CONFIRMATION`——等待申请取消确认； - `CANCELED`——取消已确认； - `NOT_CANCELED`——未收到取消确认。
type V1CancellationStateStatus string

const (
	V1CancellationStateStatusStatusUnspecified V1CancellationStateStatus = "STATUS_UNSPECIFIED"
	V1CancellationStateStatusConfirmation      V1CancellationStateStatus = "CONFIRMATION"
	V1CancellationStateStatusCanceled          V1CancellationStateStatus = "CANCELED"
	V1CancellationStateStatusNOTCanceled       V1CancellationStateStatus = "NOT_CANCELED"
)

// 取消原因。
type V1CancellationState struct {
	CancellationStatus V1CancellationStateStatus          `json:"cancellation_status"`
	CancellationError  CancellationStateCancellationError `json:"cancellation_error"`
}

// AttentionReasons values
type AttentionReasons string

const (
	AttentionReasonsOrderAttentionTypeUnspecified AttentionReasons = "ORDER_ATTENTION_TYPE_UNSPECIFIED" // 未指定；
	AttentionReasonsOLD                           AttentionReasons = "OLD"                              // 过期申请；
	AttentionReasonsTimeSlotExpired               AttentionReasons = "TIME_SLOT_EXPIRED"                // 时间段已过期
)

type V1FbpOrderGetResponse struct {
	OrderNumber        string                 `json:"order_number"` // 交货编号。
	Status             V1OrderStatus          `json:"status"`
	SupplyID           string                 `json:"supply_id"`           // 交货申请标识符。
	AttentionReasons   []V1OrderAttentionType `json:"attention_reasons"`   // 警告原因： - `ORDER_ATTENTION_TYPE_UNSPECIFIED`——未指定； - `OLD`——过期申请； - `TIME_SLOT_EXPIRED`——时间段已过期。
	DraftID            int64                  `json:"draft_id"`            // 草稿标识符。
	RowVersion         int64                  `json:"row_version"`         // 草稿的当前版本标识符。
	BundleUuid         string                 `json:"bundle_uuid"`         // 组成商品标识符。
	Locked             bool                   `json:"locked"`              // `true`，如果无法编辑交货。
	PackageUnitsCount  int32                  `json:"package_units_count"` // 货位数量。
	ReceiveDate        string                 `json:"receive_date"`        // 交货接收日期和时间。
	WarehouseID        int64                  `json:"warehouse_id"`        // 仓库标识符。
	CanBeCancelled     bool                   `json:"can_be_cancelled"`    // `true`，如果申请可以取消。
	HasLabel           bool                   `json:"has_label"`           // `true`，如果有标签。
	ID                 int64                  `json:"id"`                  // 交货申请标识符。
	CancellationState  V1CancellationState    `json:"cancellation_state"`
	CreatedDate        string                 `json:"created_date"` // 交货创建日期。
	DeliveryDetails    Fbpv1DeliveryDetails   `json:"delivery_details"`
	HasConsignmentNote bool                   `json:"has_consignment_note"` // `true`，如果有已签署的文件。
}

type V1FbpDraftPickupDlvEditRequest struct {
	PickupDetails V1FbpDraftPickupDlvEditRequestDeliveryDetails `json:"pickup_details"`
	RowVersion    int64                                         `json:"row_version"` // 草稿的当前版本标识符。
	SupplyID      string                                        `json:"supply_id"`   // 交货标识符。
}

type V1FbpCreateConsignmentNoteResponse struct {
	Code string `json:"code"` // 货物运单标识符。
}

// 配送详细信息。
type V1FbpDraftPickupCreateRequestDeliveryDetails struct {
	Address     string `json:"address"`      // 地址。
	Comment     string `json:"comment"`      // 备注。
	Date        string `json:"date"`         // 送货日期。
	SenderName  string `json:"sender_name"`  // 发件人姓名。
	SenderPhone string `json:"sender_phone"` // 发件人电话号码。
}

// 已完成的交货状态： - `ARCHIVE_STATUS_UNSPECIFIED`：未指定； - `COMPLETED`：已完成； - `REJECTED_AT_SUPPLY_WAREHOUSE`：被仓库拒绝； - `CANCELLED_BY...
type V1ArchiveStatus string

const (
	V1ArchiveStatusArchiveStatusUnspecified  V1ArchiveStatus = "ARCHIVE_STATUS_UNSPECIFIED"
	V1ArchiveStatusCompleted                 V1ArchiveStatus = "COMPLETED"
	V1ArchiveStatusRejectedATSupplyWarehouse V1ArchiveStatus = "REJECTED_AT_SUPPLY_WAREHOUSE"
	V1ArchiveStatusCancelledBYSeller         V1ArchiveStatus = "CANCELLED_BY_SELLER"
)

type V1OrderDraftValidationErrorErrorType string

const (
	V1OrderDraftValidationErrorErrorTypeErrorTypeUnspecified                                 V1OrderDraftValidationErrorErrorType = "ERROR_TYPE_UNSPECIFIED"
	V1OrderDraftValidationErrorErrorTypeOrderDraftLocked                                     V1OrderDraftValidationErrorErrorType = "ORDER_DRAFT_LOCKED"
	V1OrderDraftValidationErrorErrorTypeDeliveryDriverNameLengthMaximumReached               V1OrderDraftValidationErrorErrorType = "DELIVERY_DRIVER_NAME_LENGTH_MAXIMUM_REACHED"
	V1OrderDraftValidationErrorErrorTypeDeliveryVehicleGenreLengthMaximumReached             V1OrderDraftValidationErrorErrorType = "DELIVERY_VEHICLE_GENRE_LENGTH_MAXIMUM_REACHED"
	V1OrderDraftValidationErrorErrorTypeDeliveryVehicleRegistrationPlateLengthMaximumReached V1OrderDraftValidationErrorErrorType = "DELIVERY_VEHICLE_REGISTRATION_PLATE_LENGTH_MAXIMUM_REACHED"
	V1OrderDraftValidationErrorErrorTypeDeliveryTPLNameLengthMaximumReached                  V1OrderDraftValidationErrorErrorType = "DELIVERY_TPL_NAME_LENGTH_MAXIMUM_REACHED"
	V1OrderDraftValidationErrorErrorTypeDeliveryTrackingNumberLengthMaximumReached           V1OrderDraftValidationErrorErrorType = "DELIVERY_TRACKING_NUMBER_LENGTH_MAXIMUM_REACHED"
	V1OrderDraftValidationErrorErrorTypeDeliveryDriverNameEmpty                              V1OrderDraftValidationErrorErrorType = "DELIVERY_DRIVER_NAME_EMPTY"
	V1OrderDraftValidationErrorErrorTypeDeliveryVehicleGenreEmpty                            V1OrderDraftValidationErrorErrorType = "DELIVERY_VEHICLE_GENRE_EMPTY"
	V1OrderDraftValidationErrorErrorTypeDeliveryVehicleRegistrationPlateEmpty                V1OrderDraftValidationErrorErrorType = "DELIVERY_VEHICLE_REGISTRATION_PLATE_EMPTY"
	V1OrderDraftValidationErrorErrorTypeDeliveryTPLNameEmpty                                 V1OrderDraftValidationErrorErrorType = "DELIVERY_TPL_NAME_EMPTY"
	V1OrderDraftValidationErrorErrorTypeDeliveryTrackingNumberEmpty                          V1OrderDraftValidationErrorErrorType = "DELIVERY_TRACKING_NUMBER_EMPTY"
	V1OrderDraftValidationErrorErrorTypeInvalidBusinessFlow                                  V1OrderDraftValidationErrorErrorType = "INVALID_BUSINESS_FLOW"
	V1OrderDraftValidationErrorErrorTypeSupplyTypeNOTSupported                               V1OrderDraftValidationErrorErrorType = "SUPPLY_TYPE_NOT_SUPPORTED"
	V1OrderDraftValidationErrorErrorTypeInvalidState                                         V1OrderDraftValidationErrorErrorType = "INVALID_STATE"
)

type V1FbpDraftDirectTimeslotEditResponseReserveFailureType string

const (
	V1FbpDraftDirectTimeslotEditResponseReserveFailureTypeReserveFailureTypeUnspecified V1FbpDraftDirectTimeslotEditResponseReserveFailureType = "RESERVE_FAILURE_TYPE_UNSPECIFIED"
	V1FbpDraftDirectTimeslotEditResponseReserveFailureTypeRequestValidation             V1FbpDraftDirectTimeslotEditResponseReserveFailureType = "REQUEST_VALIDATION"
	V1FbpDraftDirectTimeslotEditResponseReserveFailureTypeInvalidReserve                V1FbpDraftDirectTimeslotEditResponseReserveFailureType = "INVALID_RESERVE"
	V1FbpDraftDirectTimeslotEditResponseReserveFailureTypeLogisticsReason               V1FbpDraftDirectTimeslotEditResponseReserveFailureType = "LOGISTICS_REASON"
	V1FbpDraftDirectTimeslotEditResponseReserveFailureTypeScheduleReason                V1FbpDraftDirectTimeslotEditResponseReserveFailureType = "SCHEDULE_REASON"
	V1FbpDraftDirectTimeslotEditResponseReserveFailureTypeNOCapacity                    V1FbpDraftDirectTimeslotEditResponseReserveFailureType = "NO_CAPACITY"
)

type V1FbpOrderDropOffDlvEditResponse struct {
	RowVersion int64 `json:"row_version"` // 草稿的当前版本标识符。
}

// 用于搜索货件的筛选器。
type PostingV1PostingFbpListRequestFilter struct {
	OfferID        string   `json:"offer_id"`        // 卖家系统中的商品标识符，即货号。
	PostingNumbers []string `json:"posting_numbers"` // 货件编号。
	Since          string   `json:"since"`           // 时间段开始。
	Statuses       []string `json:"statuses"`        // 货件状态。
	To             string   `json:"to"`              // 时间段结束。
	Name           string   `json:"name"`            // 商品名称。
}

// 排序方向： - `ASC`——升序； - `DESC`——降序。
type PostingV1PostingFbpListRequestSortDir string

const (
	PostingV1PostingFbpListRequestSortDirASC  PostingV1PostingFbpListRequestSortDir = "ASC"
	PostingV1PostingFbpListRequestSortDirDesc PostingV1PostingFbpListRequestSortDir = "DESC"
)

// SortBy values
type SortBy string

const (
	SortByLastChangeStatusDate SortBy = "last_change_status_date" // 按最后一次状态变更日期排序；
	SortByInProcessAt          SortBy = "in_process_at"           // 按开始处理日期排序
)

type PostingV1PostingFbpListRequest struct {
	Cursor  string                                `json:"cursor"` // 用于选择下一批数据的指针。
	Filter  PostingV1PostingFbpListRequestFilter  `json:"filter"`
	Limit   int64                                 `json:"limit"`   // 响应中返回的值数量。
	SortBy  SortBy                                `json:"sort_by"` // 货件排序参数： - `last_change_status_date`——按最后一次状态变更日期排序； - `in_process_at`——按开始处理日期排序。
	SortDir PostingV1PostingFbpListRequestSortDir `json:"sort_dir"`
}

// 交货商品汇总信息。
type V1ArchiveSkuSummary struct {
	RoundedTotalVolumeInLitres float64 `json:"rounded_total_volume_in_litres"` // 商品总体积（升）。
	TotalItemsCount            int64   `json:"total_items_count"`              // 交货中的SKU数量。
	TotalQuantity              int64   `json:"total_quantity"`                 // 交货中的商品数量。
}

// 配送详情。
type V1FbpDraftDropOffCreateRequestDeliveryDetails struct {
	DropOffDate         string `json:"drop_off_date"`          // 送货日期。
	DropOffPointID      int64  `json:"drop_off_point_id"`      // 揽收点标识符。
	DropOffProvinceUuid string `json:"drop_off_province_uuid"` // 省份唯一标识符。
}

type V1FbpDraftDropOffCreateRequest struct {
	BundleID          string                                        `json:"bundle_id"` // 验证后的商品列表标识符。
	DeliveryDetails   V1FbpDraftDropOffCreateRequestDeliveryDetails `json:"delivery_details"`
	PackageUnitsCount int32                                         `json:"package_units_count"` // 货位数量。
	WarehouseID       int64                                         `json:"warehouse_id"`        // 卖家仓库标识符。
}

type V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason string

const (
	V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReasonEmptyTimeslotsReasonUnspecified V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason = "EMPTY_TIMESLOTS_REASON_UNSPECIFIED"
	V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReasonLogisticsUnknown                V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason = "LOGISTICS_UNKNOWN"
	V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReasonNORoute                         V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason = "NO_ROUTE"
	V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReasonNORouteSchedules                V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason = "NO_ROUTE_SCHEDULES"
	V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReasonNOLogisticsCapacity             V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason = "NO_LOGISTICS_CAPACITY"
	V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReasonScheduleUnknown                 V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason = "SCHEDULE_UNKNOWN"
	V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReasonNOTEnoughCapacity               V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason = "NOT_ENOUGH_CAPACITY"
	V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReasonNOTEnoughTrucks                 V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason = "NOT_ENOUGH_TRUCKS"
	V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReasonLimitsNOTAvailable              V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason = "LIMITS_NOT_AVAILABLE"
	V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReasonCrossDockReserveMissing         V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason = "CROSS_DOCK_RESERVE_MISSING"
	V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReasonScheduleReserveMissing          V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason = "SCHEDULE_RESERVE_MISSING"
)

// Reasons values
type Reasons string

const (
	ReasonsEmptyTimeslotsReasonUnspecified Reasons = "EMPTY_TIMESLOTS_REASON_UNSPECIFIED" // 未定义；
	ReasonsLogisticsUnknown                Reasons = "LOGISTICS_UNKNOWN"                  // 物流方未知错误；
	ReasonsNORoute                         Reasons = "NO_ROUTE"                           // 没有路线；
	ReasonsNORouteSchedules                Reasons = "NO_ROUTE_SCHEDULES"                 // 路线上没有排期；
	ReasonsNOLogisticsCapacity             Reasons = "NO_LOGISTICS_CAPACITY"              // 路线上可用的时段不足；
	ReasonsScheduleUnknown                 Reasons = "SCHEDULE_UNKNOWN"                   // 排期方未知错误；
	ReasonsNOTEnoughCapacity               Reasons = "NOT_ENOUGH_CAPACITY"                // 仓库可用时段不足；
	ReasonsNOTEnoughTrucks                 Reasons = "NOT_ENOUGH_TRUCKS"                  // 车辆车位不足；
	ReasonsLimitsNOTAvailable              Reasons = "LIMITS_NOT_AVAILABLE"               // 仓库未设置限制；
	ReasonsCrossDockReserveMissing         Reasons = "CROSS_DOCK_RESERVE_MISSING"         // 仓库未预留越库配送容量；
	ReasonsScheduleReserveMissing          Reasons = "SCHEDULE_RESERVE_MISSING"           // 缺少必要的排期预留
)

type V1FbpDraftDirectGetTimeslotResponse struct {
	Reasons               []V1FbpDraftDirectGetTimeslotResponseEmptyTimeslotsReason `json:"reasons"`                 // 缺少时间段的原因： - `EMPTY_TIMESLOTS_REASON_UNSPECIFIED`——未定义； - `LOGISTICS_UNKNOWN`——物流方未知错误； - `NO_ROUTE`——没有路线； - `NO_ROUTE_S...
	Timeslots             []V1FbpDraftDirectGetTimeslotResponseTimeslot             `json:"timeslots"`               // 可用时间段列表。
	WarehouseTimezoneName string                                                    `json:"warehouse_timezone_name"` // 卖家仓库的时区。
}

// 错误信息。
// Errors values
type Errors string

const (
	ErrorsErrorTypeUnspecified                                 Errors = "ERROR_TYPE_UNSPECIFIED"                                     // 未定义；
	ErrorsOrderDraftLocked                                     Errors = "ORDER_DRAFT_LOCKED"                                         // 草稿被锁定；
	ErrorsDeliveryDriverNameLengthMaximumReached               Errors = "DELIVERY_DRIVER_NAME_LENGTH_MAXIMUM_REACHED"                // 司机姓名长度超限；
	ErrorsDeliveryVehicleGenreLengthMaximumReached             Errors = "DELIVERY_VEHICLE_GENRE_LENGTH_MAXIMUM_REACHED"              // 车辆类型长度超限；
	ErrorsDeliveryVehicleRegistrationPlateLengthMaximumReached Errors = "DELIVERY_VEHICLE_REGISTRATION_PLATE_LENGTH_MAXIMUM_REACHED" // 车牌号长度超限；
	ErrorsDeliveryTPLNameLengthMaximumReached                  Errors = "DELIVERY_TPL_NAME_LENGTH_MAXIMUM_REACHED"                   // 第三方承运人名称长度超限；
	ErrorsDeliveryTrackingNumberLengthMaximumReached           Errors = "DELIVERY_TRACKING_NUMBER_LENGTH_MAXIMUM_REACHED"            // 运单号长度超限；
	ErrorsDeliveryDriverNameEmpty                              Errors = "DELIVERY_DRIVER_NAME_EMPTY"                                 // 未填写司机姓名；
	ErrorsDeliveryVehicleGenreEmpty                            Errors = "DELIVERY_VEHICLE_GENRE_EMPTY"                               // 未填写车辆类型；
	ErrorsDeliveryVehicleRegistrationPlateEmpty                Errors = "DELIVERY_VEHICLE_REGISTRATION_PLATE_EMPTY"                  // 未填写车牌号；
	ErrorsDeliveryTPLNameEmpty                                 Errors = "DELIVERY_TPL_NAME_EMPTY"                                    // 未填写第三方承运人名称；
	ErrorsDeliveryTrackingNumberEmpty                          Errors = "DELIVERY_TRACKING_NUMBER_EMPTY"                             // 未填写运单号；
	ErrorsInvalidBusinessFlow                                  Errors = "INVALID_BUSINESS_FLOW"                                      // 业务流程无效；
	ErrorsSupplyTypeNOTSupported                               Errors = "SUPPLY_TYPE_NOT_SUPPORTED"                                  // 不支持该交货类型；
	ErrorsInvalidState                                         Errors = "INVALID_STATE"                                              // 状态无效
)

type V1OrderDraftValidationError struct {
	Errors []V1OrderDraftValidationErrorErrorType `json:"errors"` // 错误类型： - `ERROR_TYPE_UNSPECIFIED`——未定义； - `ORDER_DRAFT_LOCKED`——草稿被锁定； - `DELIVERY_DRIVER_NAME_LENGTH_MAXIMUM_REACHED`——司...
}

type V1FbpDraftDirectTplDlvEditResponse struct {
	IsError    bool                        `json:"is_error"`    // `true`，前提是有错误。
	RowVersion int64                       `json:"row_version"` // 草稿的当前版本标识符。
	Error      V1OrderDraftValidationError `json:"error"`
}

type V1FbpDraftPickupCreateRequest struct {
	BundleID          string                                       `json:"bundle_id"` // 已校验商品列表的标识符。
	DeliveryDetails   V1FbpDraftPickupCreateRequestDeliveryDetails `json:"delivery_details"`
	PackageUnitsCount int32                                        `json:"package_units_count"` // 包装单位数量。
	WarehouseID       int64                                        `json:"warehouse_id"`        // 仓库标识符。
}

// 交货注册错误： - `ORDER_ERROR_TYPE_UNSPECIFIED` — 未知订单错误类型； - `INVALID_NUMBER_OF_PACKAGE_UNITS` — 申请中货位数量错误； - `MAXIMUM_NUMBER_...
type V1OrderErrorType string

const (
	V1OrderErrorTypeOrderErrorTypeUnspecified       V1OrderErrorType = "ORDER_ERROR_TYPE_UNSPECIFIED"
	V1OrderErrorTypeInvalidNumberOFPackageUnits     V1OrderErrorType = "INVALID_NUMBER_OF_PACKAGE_UNITS"
	V1OrderErrorTypeMaximumNumberOFUniqueSKUReached V1OrderErrorType = "MAXIMUM_NUMBER_OF_UNIQUE_SKU_REACHED"
	V1OrderErrorTypeMaximumBundleVolumeReached      V1OrderErrorType = "MAXIMUM_BUNDLE_VOLUME_REACHED"
	V1OrderErrorTypeBundleIDEmpty                   V1OrderErrorType = "BUNDLE_ID_EMPTY"
	V1OrderErrorTypeInvalidSupplyType               V1OrderErrorType = "INVALID_SUPPLY_TYPE"
	V1OrderErrorTypeInvalidTimeslot                 V1OrderErrorType = "INVALID_TIMESLOT"
	V1OrderErrorTypeInvalidWHCNumber                V1OrderErrorType = "INVALID_WHC_NUMBER"
	V1OrderErrorTypeDraftLocked                     V1OrderErrorType = "DRAFT_LOCKED"
	V1OrderErrorTypeDropOFFPointsISEmpty            V1OrderErrorType = "DROP_OFF_POINTS_IS_EMPTY"
	V1OrderErrorTypeWarehouseISEmpty                V1OrderErrorType = "WAREHOUSE_IS_EMPTY"
	V1OrderErrorTypeBusinessFlowTypeISEmpty         V1OrderErrorType = "BUSINESS_FLOW_TYPE_IS_EMPTY"
	V1OrderErrorTypeWASCancelled                    V1OrderErrorType = "WAS_CANCELLED"
	V1OrderErrorTypePickUPDetailsISEmpty            V1OrderErrorType = "PICK_UP_DETAILS_IS_EMPTY"
	V1OrderErrorTypeInvalidPickUPDetails            V1OrderErrorType = "INVALID_PICK_UP_DETAILS"
	V1OrderErrorTypeInvalidPickUPDate               V1OrderErrorType = "INVALID_PICK_UP_DATE"
	V1OrderErrorTypeInternalError                   V1OrderErrorType = "INTERNAL_ERROR"
)

type V1FbpDraftPickupDlvEditResponse struct {
	RowVersion int64 `json:"row_version"` // 草稿的当前版本标识符。
}

// 买家看到的价格。
type MoneyMoneyCustomerPrice struct {
	Amount   string `json:"amount"`   // 金额。
	Currency string `json:"currency"` // 货币单位。
}

type V1FbpDraftDirectSellerDlvCreateResponse struct {
	DraftID    int64  `json:"draft_id"`    // 草稿标识符。
	RowVersion int64  `json:"row_version"` // 草稿的当前版本标识符。
	SupplyID   string `json:"supply_id"`   // 供货申请标识符。
}

// 拒绝交货的原因。
// Code values
type Code string

const (
	CodeDeclineReasonCodeUnspecified       Code = "DECLINE_REASON_CODE_UNSPECIFIED"        // ：未指定；
	CodeCannotCreateSupplyONTPF            Code = "CANNOT_CREATE_SUPPLY_ON_TPF"            // ：无法在3PF创建交货；
	CodeDropOFFPointClosed                 Code = "DROP_OFF_POINT_CLOSED"                  // ：揽收点已关闭；
	CodeCodeSupplyLost                     Code = "CODE_SUPPLY_LOST"                       // ：交货丢失；
	CodeCourierPickUPRejectedBYSeller      Code = "COURIER_PICK_UP_REJECTED_BY_SELLER"     // ：卖家拒绝快递交货取件；
	CodeBondedDocumentsRejectedBYWarehouse Code = "BONDED_DOCUMENTS_REJECTED_BY_WAREHOUSE" // ：保税文件问题
)

type V1ArchiveDeclineReason struct {
	Code    Code   `json:"code"`    // 拒绝交货原因代码： - `DECLINE_REASON_CODE_UNSPECIFIED`：未指定； - `CANNOT_CREATE_SUPPLY_ON_TPF`：无法在3PF创建交货； - `DROP_OFF_POINT_CLOSED`...
	Message string `json:"message"` // 拒绝原因说明。
}

type V1FbpArchiveListResponseItem struct {
	BundleID          string                 `json:"bundle_id"`    // 已验证商品清单的标识符。
	CreatedDate       string                 `json:"created_date"` // 交货申请创建日期。
	DeclineReason     V1ArchiveDeclineReason `json:"decline_reason"`
	DeliveryDetails   Fbpv1DeliveryDetails   `json:"delivery_details"`
	ExternalOrderID   string                 `json:"external_order_id"` // 合作仓库自身系统已完成交货的标识符。
	RowVersion        int64                  `json:"row_version"`       // 草稿的当前版本标识符。
	SupplyID          string                 `json:"supply_id"`         // 交货标识符。
	WarehouseID       int64                  `json:"warehouse_id"`      // 仓库标识符。
	BundleSKUSummary  V1ArchiveSkuSummary    `json:"bundle_sku_summary"`
	OrderDraftID      int64                  `json:"order_draft_id"` // 交货草稿标识符。
	Status            V1ArchiveStatus        `json:"status"`
	WhcOrderID        int64                  `json:"whc_order_id"`        // 合作仓库已完成交货的标识符。
	HasAct            bool                   `json:"has_act"`             // `true`，前提是已生成交接单。
	PackageUnitsCount int32                  `json:"package_units_count"` // 货位数量。
	ActFileUuid       string                 `json:"act_file_uuid"`       // 验收证明书标识符。
	HasLabel          bool                   `json:"has_label"`           // `true`，前提是已生成标签。
	ReceiveDate       string                 `json:"receive_date"`        // 交货接收日期和时间。
}

type V1FbpArchiveListResponse struct {
	LastID  int64                          `json:"last_id"`  // 页面上最后一个值的标识符。
	HasNext bool                           `json:"has_next"` // `true`，前提是本次响应未返回所有数据。
	Items   []V1FbpArchiveListResponseItem `json:"items"`    // 已完成交货。
}

type V1FbpDraftDirectDeleteRequest struct {
	SupplyID string `json:"supply_id"` // 交货标识符。
}

type V1BundleItemError string

const (
	V1BundleItemErrorBundleItemErrorUnspecified V1BundleItemError = "BUNDLE_ITEM_ERROR_UNSPECIFIED"
	V1BundleItemErrorOUTOFAssortment            V1BundleItemError = "OUT_OF_ASSORTMENT"
	V1BundleItemErrorInvalid                    V1BundleItemError = "INVALID"
	V1BundleItemErrorIncompatibleWarehouse      V1BundleItemError = "INCOMPATIBLE_WAREHOUSE"
	V1BundleItemErrorInvalidBarcode             V1BundleItemError = "INVALID_BARCODE"
	V1BundleItemErrorMultiplicity               V1BundleItemError = "MULTIPLICITY"
	V1BundleItemErrorNOPrice                    V1BundleItemError = "NO_PRICE"
	V1BundleItemErrorBanned                     V1BundleItemError = "BANNED"
	V1BundleItemErrorDuplicateItems             V1BundleItemError = "DUPLICATE_ITEMS"
	V1BundleItemErrorZeroQuantity               V1BundleItemError = "ZERO_QUANTITY"
	V1BundleItemErrorQuantityGreaterThenMAX     V1BundleItemError = "QUANTITY_GREATER_THEN_MAX"
	V1BundleItemErrorNOSales                    V1BundleItemError = "NO_SALES"
	V1BundleItemErrorSurplus                    V1BundleItemError = "SURPLUS"
	V1BundleItemErrorAvailabilityISEmpty        V1BundleItemError = "AVAILABILITY_IS_EMPTY"
)

type V1FbpDraftDropOffRegistrateResponseRegistrationErrorBundleError struct {
	Errors []V1BundleItemError `json:"errors"` // 错误： - `BUNDLE_ITEM_ERROR_UNSPECIFIED`——未指定； - `OUT_OF_ASSORTMENT`——商品不在交货品类中； - `INVALID`——状态不正确； - `INCOMPATIBLE_WAREHO...
	SKU    int64               `json:"sku"`    // Ozon 系统中的商品标识符（SKU）。
}

// 错误。
type V1FbpDraftDropOffRegistrateResponseRegistrationError struct {
	BundleErrors []V1FbpDraftDropOffRegistrateResponseRegistrationErrorBundleError `json:"bundle_errors"` // 商品验证列表错误。
	OrderError   V1OrderErrorType                                                  `json:"order_error"`
}

type V1FbpDraftDropOffRegistrateResponse struct {
	RowVersion int64                                                `json:"row_version"` // 草稿的当前版本标识符。
	Error      V1FbpDraftDropOffRegistrateResponseRegistrationError `json:"error"`
	IsError    bool                                                 `json:"is_error"` // `true`，前提是有错误。
}

type Fbpv1Timeslot struct {
	TimeslotEnd   string `json:"timeslot_end"`   // 时间段结束日期。
	TimeslotStart string `json:"timeslot_start"` // 时间段开始日期。
}

type V1FbpOrderDropOffCancelResponse struct {
	IsError    bool                   `json:"is_error"`    // `true`，前提是有错误。
	RowVersion int64                  `json:"row_version"` // 草稿的当前版本标识符。
	Error      V1OrderValidationError `json:"error"`
}

type V1FbpDraftPickUpProductValidateRequestSkuItem struct {
	Count int32 `json:"count"` // 交货商品数量。
	SKU   int64 `json:"sku"`   // 商品标识符（SKU）。
}

type V1FbpDraftDropOffDlvEditRequest struct {
	DropOffDate         string `json:"drop_off_date"`          // 送货日期。
	DropOffPointID      int64  `json:"drop_off_point_id"`      // 揽收点标识符。
	DropOffProvinceUuid string `json:"drop_off_province_uuid"` // 省份唯一标识符。
	RowVersion          int64  `json:"row_version"`            // 草稿的当前版本标识符。
	SupplyID            string `json:"supply_id"`              // 交货申请标识符。
}

type V1FbpOrderListRequest struct {
	Count  int32 `json:"count"`   // 响应中的交货数量。
	LastID int64 `json:"last_id"` // 页面上最后一次交货的标识符。首次请求时请将此字段留空。 如需获取后续数据，请填写上一次请求响应中最后一次交货的`id`。
}

// 休息时间信息。
type V1FbpOrderDropOffTimetableResponseCalendarCalendarItemTimeslotWithTimeBreak struct {
	TimeslotStart string `json:"timeslot_start"` // 结束时间。
	TimeslotEnd   string `json:"timeslot_end"`   // 开始时间。
}

// 营业时间信息。
type V1FbpOrderDropOffTimetableResponseCalendarCalendarItemTimeslotWithTime struct {
	TimeslotEnd   string `json:"timeslot_end"`   // 开始时间。
	TimeslotStart string `json:"timeslot_start"` // 结束时间。
}

// 日期信息。
type V1FbpOrderDropOffTimetableResponseCalendarCalendarItem struct {
	BreakHours   V1FbpOrderDropOffTimetableResponseCalendarCalendarItemTimeslotWithTimeBreak `json:"break_hours"`
	IsHoliday    bool                                                                        `json:"is_holiday"` // `true`，表示休息日。
	OpeningHours V1FbpOrderDropOffTimetableResponseCalendarCalendarItemTimeslotWithTime      `json:"opening_hours"`
}

type V1FbpOrderDropOffTimetableResponseCalendar struct {
	CalendarItem V1FbpOrderDropOffTimetableResponseCalendarCalendarItem `json:"calendar_item"`
	DayOfWeek    V1DayOfWeek                                            `json:"day_of_week"`
}

type V1FbpOrderDropOffTimetableResponse struct {
	Calendar []V1FbpOrderDropOffTimetableResponseCalendar `json:"calendar"` // 接收点的营业时间信息。
}

// 包装类型： - `BUNDLE_ITEM_SHIPMENT_TYPE_GENERAL`——常规产品； - `BUNDLE_ITEM_SHIPMENT_TYPE_BOX`——盒装； - `BUNDLE_ITEM_SHIPMENT_TYPE_P...
type V1BundleItemShipmentType string

const (
	V1BundleItemShipmentTypeBundleItemShipmentTypeGeneral V1BundleItemShipmentType = "BUNDLE_ITEM_SHIPMENT_TYPE_GENERAL"
	V1BundleItemShipmentTypeBundleItemShipmentTypeBOX     V1BundleItemShipmentType = "BUNDLE_ITEM_SHIPMENT_TYPE_BOX"
	V1BundleItemShipmentTypeBundleItemShipmentTypePallet  V1BundleItemShipmentType = "BUNDLE_ITEM_SHIPMENT_TYPE_PALLET"
)

type V1FbpDraftDirectSellerDlvEditResponse struct {
	Error      V1OrderDraftValidationError `json:"error"`
	IsError    bool                        `json:"is_error"`    // `true`，前提是有错误。
	RowVersion int64                       `json:"row_version"` // 草稿的当前版本标识符。
}

type V1FbpDraftDropOffProductValidateRequestSkuItem struct {
	Count int32 `json:"count"` // 数量。
	SKU   int64 `json:"sku"`   // Ozon系统中的商品标识符—— SKU。
}

type V1FbpDraftDropOffProductValidateRequest struct {
	Skus        []V1FbpDraftDropOffProductValidateRequestSkuItem `json:"skus"`         // Ozon系统中的商品标识符—— SKU。
	WarehouseID int64                                            `json:"warehouse_id"` // 仓库标识符。
}

// RejectionReasons values
type RejectionReasons string

const (
	RejectionReasonsBundleItemErrorUnspecified RejectionReasons = "BUNDLE_ITEM_ERROR_UNSPECIFIED" // 未指定；
	RejectionReasonsOUTOFAssortment            RejectionReasons = "OUT_OF_ASSORTMENT"             // 商品不在交货范围内；
	RejectionReasonsInvalid                    RejectionReasons = "INVALID"                       // 状态不正确；
	RejectionReasonsIncompatibleWarehouse      RejectionReasons = "INCOMPATIBLE_WAREHOUSE"        // 仓库标识符不正确；
	RejectionReasonsInvalidBarcode             RejectionReasons = "INVALID_BARCODE"               // 未填写条形码；
	RejectionReasonsMultiplicity               RejectionReasons = "MULTIPLICITY"                  // 商品数量不是包装的整数倍；
	RejectionReasonsNOPrice                    RejectionReasons = "NO_PRICE"                      // 未填写价格；
	RejectionReasonsBanned                     RejectionReasons = "BANNED"                        // 商品被封禁；
	RejectionReasonsZeroQuantity               RejectionReasons = "ZERO_QUANTITY"                 // 商品数量不能为 0；
	RejectionReasonsQuantityGreaterThenMAX     RejectionReasons = "QUANTITY_GREATER_THEN_MAX"     // 商品数量超过单个SKU的最大值；
	RejectionReasonsNOSales                    RejectionReasons = "NO_SALES"                      // 商品超过60天无销售；
	RejectionReasonsSurplus                    RejectionReasons = "SURPLUS"                       // 仓库中的商品库存可供销售90天；
	RejectionReasonsAvailabilityISEmpty        RejectionReasons = "AVAILABILITY_IS_EMPTY"         // 无商品可售性信息
)

type V1FbpDraftDropOffProductValidateResponseRejectedItem struct {
	Volume           float64             `json:"volume"`            // 商品体积。
	Barcode          string              `json:"barcode"`           // 商品条形码。
	IconName         string              `json:"icon_name"`         // 商品图片链接。
	Name             string              `json:"name"`              // 商品名称。
	OfferID          string              `json:"offer_id"`          // 卖家系统中的商品标识符——货号。
	Quantity         int32               `json:"quantity"`          // 商品数量。
	RejectionReasons []V1BundleItemError `json:"rejection_reasons"` // 拒收原因： - `BUNDLE_ITEM_ERROR_UNSPECIFIED`——未指定； - `OUT_OF_ASSORTMENT`——商品不在交货范围内； - `INVALID`——状态不正确； - `INCOMPATIBLE_WARE...
	SKU              int64               `json:"sku"`               // Ozon系统中的商品标识符—— SKU。
}

type V1FbpDraftDropOffProductValidateResponseApprovedItem struct {
	IconName string  `json:"icon_name"` // 商品图片链接。
	Name     string  `json:"name"`      // 商品名称。
	OfferID  string  `json:"offer_id"`  // 卖家系统中的商品标识符——货号。
	Quantity int32   `json:"quantity"`  // 商品数量。
	SKU      int64   `json:"sku"`       // Ozon系统中的商品标识符—— SKU。
	Volume   float64 `json:"volume"`    // 商品体积。
	Barcode  string  `json:"barcode"`   // 商品条形码。
}

type V1FbpDraftDropOffProductValidateResponse struct {
	BundleID        string                                                 `json:"bundle_id"`        // 验证后的商品列表标识符。
	RejectedItems   []V1FbpDraftDropOffProductValidateResponseRejectedItem `json:"rejected_items"`   // 被拒绝的商品。
	ApprovedItems   []V1FbpDraftDropOffProductValidateResponseApprovedItem `json:"approved_items"`   // 已接收的商品。
	BundleGenerated bool                                                   `json:"bundle_generated"` // `true`，前提是已创建商品成分信息。
}

type V1FbpDraftDropOffDeleteRequest struct {
	SupplyID string `json:"supply_id"` // 交货申请标识符。
}

// 配送详细信息。
type V1fbpDeliveryDetails struct {
	DropOffPoint  DetailsDropOffPointDetails     `json:"drop_off_point"`
	PickupDetails V1DeliveryDetailsPickUpDetails `json:"pickup_details"`
	SupplyType    DetailsSupplyType              `json:"supply_type"`
	DirectDetails V1DeliveryDetailsDirectDetails `json:"direct_details"`
}

// 拒绝原因。
type FbpDraftGetResponseDeclineReason struct {
	FailedSKUIds []string `json:"failed_sku_ids"` // 不正确的SKU标识符。
	Message      string   `json:"message"`        // 拒绝文本。
}

// 草稿状态: - `DRAFT_STATUS_UNSPECIFIED` — 未定义; - `NEW` — 新的; - `SUPPLY_VARIANT_CONFIRMATION` — 等待确认; - `SUPPLY_NOT_CONFIRMED`...
type V1DraftStatus string

const (
	V1DraftStatusDraftStatusUnspecified    V1DraftStatus = "DRAFT_STATUS_UNSPECIFIED"
	V1DraftStatusNEW                       V1DraftStatus = "NEW"
	V1DraftStatusSupplyVariantConfirmation V1DraftStatus = "SUPPLY_VARIANT_CONFIRMATION"
	V1DraftStatusSupplyNOTConfirmed        V1DraftStatus = "SUPPLY_NOT_CONFIRMED"
)

type V1FbpDraftGetResponse struct {
	Status                  V1DraftStatus                    `json:"status"`
	BundleID                string                           `json:"bundle_id"` // 验证后商品的列表标识符。
	CancellationState       V1CancellationState              `json:"cancellation_state"`
	DeliveryDetails         V1fbpDeliveryDetails             `json:"delivery_details"`
	Locked                  bool                             `json:"locked"`              // `true`，如果草稿被封锁。
	SupplyID                string                           `json:"supply_id"`           // 交货标识符。
	CreatedAt               string                           `json:"created_at"`          // 草稿创建日期。
	DeletedAt               string                           `json:"deleted_at"`          // 草稿删除日期。
	Editable                bool                             `json:"editable"`            // `true`，如果草稿可以修改。
	IsCancelable            bool                             `json:"is_cancelable"`       // `true`，如果草稿可以取消。
	PackageUnitsCount       int32                            `json:"package_units_count"` // 货位数量。
	DeclineReason           FbpDraftGetResponseDeclineReason `json:"decline_reason"`
	ID                      int64                            `json:"id"`                        // 草稿标识符。
	IsRegistrationAvailable bool                             `json:"is_registration_available"` // `true`，如果可注册。
	RowVersion              int64                            `json:"row_version"`               // 草稿的当前版本标识符。
	WarehouseID             int64                            `json:"warehouse_id"`              // 仓库标识符。
	IsDeletable             bool                             `json:"is_deletable"`              // `true`，如果草稿可以删除。
}

type V1FbpDraftDropOffCreateResponse struct {
	DraftID    int64  `json:"draft_id"`    // 草稿标识符。
	RowVersion int64  `json:"row_version"` // 草稿的当前版本标识符。
	SupplyID   string `json:"supply_id"`   // 交货申请标识符。
}

// 发件人详细信息。
type V1FbpOrderPickUpDlvEditRequestPickUpDetails struct {
	SenderName  string `json:"sender_name"`  // 发件人姓名。
	SenderPhone string `json:"sender_phone"` // 发件人电话号码。
}

type V1FbpOrderPickUpDlvEditRequest struct {
	PickupDetails V1FbpOrderPickUpDlvEditRequestPickUpDetails `json:"pickup_details"`
	RowVersion    int64                                       `json:"row_version"` // 草稿的当前版本标识符。
	SupplyID      string                                      `json:"supply_id"`   // 交货标识符。
}

type V1FbpDraftPickUpDeleteResponse struct {
	CancellationState V1CancellationState `json:"cancellation_state"`
	RowVersion        int64               `json:"row_version"` // 草稿的当前版本标识符。
}

type FbpWarehouseListResponseWarehouse struct {
	IsBonded         bool                                     `json:"is_bonded"`     // `true`，表示该仓库为保税仓。
	Name             string                                   `json:"name"`          // 仓库名称。
	PartnerName      string                                   `json:"partner_name"`  // 合作伙伴名称。
	SupplyTypes      []int32                                  `json:"supply_types"`  // 交货类型。
	TimezoneName     string                                   `json:"timezone_name"` // 仓库所在时区。
	AddressDetailing FbpWarehouseListResponseAddressDetailing `json:"address_detailing"`
	ID               int64                                    `json:"id"` // 仓库标识符。
}

type V1FbpDraftPickUpProductValidateResponseApprovedItem struct {
	Barcode  string  `json:"barcode"`   // 条形码。
	IconName string  `json:"icon_name"` // 商品图片链接。
	Name     string  `json:"name"`      // 商品名称。
	OfferID  string  `json:"offer_id"`  // 卖家系统中的商品货号。
	Quantity int32   `json:"quantity"`  // 商品数量。
	SKU      int64   `json:"sku"`       // 商品标识符（SKU）。
	Volume   float64 `json:"volume"`    // 商品体积。
}

type V1FbpDraftPickUpProductValidateResponseRejectedItem struct {
	IconName         string              `json:"icon_name"`         // 商品图片链接。
	Name             string              `json:"name"`              // 商品名称。
	OfferID          string              `json:"offer_id"`          // 卖家系统中的商品货号。
	Quantity         int32               `json:"quantity"`          // 商品数量。
	RejectionReasons []V1BundleItemError `json:"rejection_reasons"` // 拒绝原因： - `BUNDLE_ITEM_ERROR_UNSPECIFIED`——未指定； - `OUT_OF_ASSORTMENT`——未找到商品； - `INVALID`——商品未创建； - `INCOMPATIBLE_WAREHOUS...
	SKU              int64               `json:"sku"`               // 商品标识符（SKU）。
	Volume           float64             `json:"volume"`            // 商品体积。
	Barcode          string              `json:"barcode"`           // 条形码。
}

type V1FbpDraftPickUpProductValidateResponse struct {
	ApprovedItems   []V1FbpDraftPickUpProductValidateResponseApprovedItem `json:"approved_items"`   // 已确认商品。
	BundleGenerated bool                                                  `json:"bundle_generated"` // `true`，前提是已创建校验商品列表。
	BundleID        string                                                `json:"bundle_id"`        // 校验商品列表标识符。
	RejectedItems   []V1FbpDraftPickUpProductValidateResponseRejectedItem `json:"rejected_items"`   // 被拒绝的商品。
}

// 超级产品标签： - `ITEM_SFBO_ATTRIBUTE_NONE`——无标签； - `ITEM_SFBO_ATTRIBUTE_SUPER_FBO`——超级产品； - `ITEM_SFBO_ATTRIBUTE_ANTI_FBO`——滞销...
type V1ItemSfboAttribute string

const (
	V1ItemSfboAttributeItemSfboAttributeNone     V1ItemSfboAttribute = "ITEM_SFBO_ATTRIBUTE_NONE"
	V1ItemSfboAttributeItemSfboAttributeSuperFBO V1ItemSfboAttribute = "ITEM_SFBO_ATTRIBUTE_SUPER_FBO"
	V1ItemSfboAttributeItemSfboAttributeAntiFBO  V1ItemSfboAttribute = "ITEM_SFBO_ATTRIBUTE_ANTI_FBO"
)

// PlacementZone values
type PlacementZone string

const (
	PlacementZoneUnspecified    PlacementZone = "UNSPECIFIED"     // 未指定；
	PlacementZoneClosedZone     PlacementZone = "CLOSED_ZONE"     // 封闭区域；
	PlacementZoneDangerousGoods PlacementZone = "DANGEROUS_GOODS" // 2–4 类危险品；
	PlacementZoneProducts       PlacementZone = "PRODUCTS"        // 食品；
	PlacementZoneSort           PlacementZone = "SORT"            // 可分拣商品；
	PlacementZoneNONSort        PlacementZone = "NON_SORT"        // 不可分拣商品；
	PlacementZoneOversize       PlacementZone = "OVERSIZE"        // 超大货物；
	PlacementZoneJewelry        PlacementZone = "JEWELRY"         // 珠宝类商品；
	PlacementZoneUnresolved     PlacementZone = "UNRESOLVED"      // 未知区域
)

// Tags values
type Tags string

const (
	TagsEvsdRequired    Tags = "EVSD_REQUIRED"    // 需要 Mercury 认证的商品；
	TagsMarkingRequired Tags = "MARKING_REQUIRED" // 需要 “诚实标志” 强制标志的商品；
	TagsMarkingPossible Tags = "MARKING_POSSIBLE" // 可能需要 “诚实标志” 标记的商品；
	TagsJewelry         Tags = "JEWELRY"          // 含珠宝属性的商品；
	TagsTraceable       Tags = "TRACEABLE"        // 可追溯商品；
	TagsEttnRequired    Tags = "ETTN_REQUIRED"    // 可追溯商品，且需要电子运输货运单；
	TagsUndefined       Tags = "UNDEFINED"        // 未知标签
)

type V1ItemResponse struct {
	VolumeInLitres      float64                  `json:"volume_in_litres"`       // 商品体积（升）。
	Name                string                   `json:"name"`                   // 商品名称。
	IsQuantEditable     bool                     `json:"is_quant_editable"`      // `true`，表示单个包装中的商品数量可修改。
	PlacementZone       PlacementZone            `json:"placement_zone"`         // 商品存放区域： - `UNSPECIFIED`——未指定； - `CLOSED_ZONE`——封闭区域； - `DANGEROUS_GOODS`——2–4 类危险品； - `PRODUCTS`——食品； - `SORT`——可分拣商品； -...
	Barcode             string                   `json:"barcode"`                // 商品条形码。
	ProductID           int64                    `json:"product_id"`             // Ozon系统中商品的标识符 — `product_id`。
	ContractorItemCode  string                   `json:"contractor_item_code"`   // 卖家系统中的商品标识符——货号。
	Tags                []string                 `json:"tags"`                   // 交货或交货申请中的商品标签。 可能的取值： - `EVSD_REQUIRED`——需要 Mercury 认证的商品； - `MARKING_REQUIRED`——需要 “诚实标志” 强制标志的商品； - `MARKING_POSSIBLE`...
	SKU                 int64                    `json:"sku"`                    // 商品在Ozon系统中的ID（SKU）。
	OfferID             string                   `json:"offer_id"`               // 商品在卖家系统中的标识符 — 货号。
	Quantity            int32                    `json:"quantity"`               // 商品数量。
	Quant               int32                    `json:"quant"`                  // 单个包装中的商品数量。
	TotalVolumeInLitres float64                  `json:"total_volume_in_litres"` // 所有商品总体积（升）。
	SfboAttribute       V1ItemSfboAttribute      `json:"sfbo_attribute"`
	ShipmentType        V1BundleItemShipmentType `json:"shipment_type"`
	IconPath            string                   `json:"icon_path"` // 商品图片链接。
}

type V1GetSupplyOrderBundleResponse struct {
	Items      []V1ItemResponse `json:"items"`       // 交货申请中的商品列表。
	TotalCount int32            `json:"total_count"` // 申请中的商品数量。
	HasNext    bool             `json:"has_next"`    // 响应中是否未返回全部商品： - `true`——请使用不同的 `last_id` 值再次请求，以获取其余数据； - `false`——响应已包含全部商品数据。
	LastID     string           `json:"last_id"`     // 当前页面最后一个值的标识符。
}

type V1FbpDraftDirectTplDlvEditRequest struct {
	TransportCompanyName string `json:"transport_company_name"` // 物流公司名称。
	RowVersion           int64  `json:"row_version"`            // 草稿的当前版本标识符。
	SupplyID             string `json:"supply_id"`              // 交货标识符。
	TrackingNumber       string `json:"tracking_number"`        // 货件跟踪号码。
}

type V1FbpOrderPickUpCancelRequest struct {
	SupplyID string `json:"supply_id"` // 交货标识符。
}

type FbpDraftDropOffProvinceListResponseProvince struct {
	PointsCount  int32  `json:"points_count"`  // 地图上接收点数量。
	ProvinceUuid string `json:"province_uuid"` // 省份唯一标识符。
	Name         string `json:"name"`          // 省份名称。
}

// 交货商品汇总信息。
type ItemBundleSummary struct {
	RoundedTotalVolumeInLitres float64 `json:"rounded_total_volume_in_litres"` // 商品总体积（升）。
	TotalItemCount             int64   `json:"total_item_count"`               // 交货中的SKU数量。
	TotalQuantity              int64   `json:"total_quantity"`                 // 交货中的商品数量。
}

// 订单详情。
type V1FbpOrderListResponseItem struct {
	AttentionReasons   []V1OrderAttentionType `json:"attention_reasons"` // 警告原因： - `ORDER_ATTENTION_TYPE_UNSPECIFIED`——未指定； - `OLD`——过期申请； - `TIME_SLOT_EXPIRED`——时间段已过期。
	BundleSummary      ItemBundleSummary      `json:"bundle_summary"`
	HasLabel           bool                   `json:"has_label"`           // `true`，如果有标签。
	PackageUnitsCount  int32                  `json:"package_units_count"` // 货位数量。
	ReceiveDate        string                 `json:"receive_date"`        // 交货接收日期和时间。
	CanBeCancelled     bool                   `json:"can_be_cancelled"`    // `true`，如果申请可以取消。
	CancellationState  V1CancellationState    `json:"cancellation_state"`
	HasConsignmentNote bool                   `json:"has_consignment_note"` // `true`，如果有已签署的文件。
	OrderNumber        string                 `json:"order_number"`         // 交货编号。
	DeliveryDetails    Fbpv1DeliveryDetails   `json:"delivery_details"`
	ID                 int64                  `json:"id"`           // 交货申请标识符。
	SupplyID           string                 `json:"supply_id"`    // 交货申请标识符。
	WarehouseID        int64                  `json:"warehouse_id"` // 仓库标识符。
	CreatedDate        string                 `json:"created_date"` // 交货创建日期。
	Locked             bool                   `json:"locked"`       // `true`，如果无法编辑交货。
	Status             V1OrderStatus          `json:"status"`
}

type V1FbpOrderListResponse struct {
	HasNext bool                         `json:"has_next"` // `true`，如果响应中未返回所有交货。
	Items   []V1FbpOrderListResponseItem `json:"items"`    // 交货。
	LastID  int64                        `json:"last_id"`  // 页面上最后一次交货的标识符。
}

type V1FbpOrderDirectCancelRequest struct {
	SupplyID string `json:"supply_id"` // 供货申请标识符。
}

type V1FbpDraftPickUpRegistrateResponseRegistrationErrorBundleError struct {
	Errors []V1BundleItemError `json:"errors"` // 错误： - `BUNDLE_ITEM_ERROR_UNSPECIFIED`——未指定； - `OUT_OF_ASSORTMENT`——商品不在交货品类中； - `INVALID`——状态不正确； - `INCOMPATIBLE_WAREHO...
	SKU    int64               `json:"sku"`    // Ozon系统中的商品标识符——SKU。
}

type V1FbpDraftDropOffProvinceListResponse struct {
	Provinces []FbpDraftDropOffProvinceListResponseProvince `json:"provinces"` // 省份列表。
}

type V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason string

const (
	V1FbpAvailableTimeslotListResponseEmptyTimeslotsReasonEmptyTimeslotsReasonUnspecified V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason = "EMPTY_TIMESLOTS_REASON_UNSPECIFIED"
	V1FbpAvailableTimeslotListResponseEmptyTimeslotsReasonLogisticsUnknown                V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason = "LOGISTICS_UNKNOWN"
	V1FbpAvailableTimeslotListResponseEmptyTimeslotsReasonNORoute                         V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason = "NO_ROUTE"
	V1FbpAvailableTimeslotListResponseEmptyTimeslotsReasonNORouteSchedules                V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason = "NO_ROUTE_SCHEDULES"
	V1FbpAvailableTimeslotListResponseEmptyTimeslotsReasonNOLogisticsCapacity             V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason = "NO_LOGISTICS_CAPACITY"
	V1FbpAvailableTimeslotListResponseEmptyTimeslotsReasonScheduleUnknown                 V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason = "SCHEDULE_UNKNOWN"
	V1FbpAvailableTimeslotListResponseEmptyTimeslotsReasonNOTEnoughCapacity               V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason = "NOT_ENOUGH_CAPACITY"
	V1FbpAvailableTimeslotListResponseEmptyTimeslotsReasonNOTEnoughTrucks                 V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason = "NOT_ENOUGH_TRUCKS"
	V1FbpAvailableTimeslotListResponseEmptyTimeslotsReasonLimitsNOTAvailable              V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason = "LIMITS_NOT_AVAILABLE"
	V1FbpAvailableTimeslotListResponseEmptyTimeslotsReasonCrossDockReserveMissing         V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason = "CROSS_DOCK_RESERVE_MISSING"
	V1FbpAvailableTimeslotListResponseEmptyTimeslotsReasonScheduleReserveMissing          V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason = "SCHEDULE_RESERVE_MISSING"
)

type V1FbpArchiveGetResponse struct {
	DeliveryDetails    Fbpv1DeliveryDetails   `json:"delivery_details"`
	HasLabel           bool                   `json:"has_label"`    // `true`，前提是已生成标签。
	SupplyID           string                 `json:"supply_id"`    // 交货标识符。
	WarehouseID        int64                  `json:"warehouse_id"` // 仓库标识符。
	DeclineReason      V1ArchiveDeclineReason `json:"decline_reason"`
	OrderDraftID       int64                  `json:"order_draft_id"` // 交货草稿标识符。
	OrderNumber        string                 `json:"order_number"`   // 已完成交货标识符。
	ReceiveDate        string                 `json:"receive_date"`   // 交货接收日期和时间。
	HasAct             bool                   `json:"has_act"`        // `true`，前提是已生成交接单。
	ID                 int64                  `json:"id"`             // 档案记录编号。
	Status             V1ArchiveStatus        `json:"status"`
	BusinessFlowTypeID int64                  `json:"business_flow_type_id"` // 交货类型标识符。
	PackageUnitsCount  int32                  `json:"package_units_count"`   // 货位数量。
	RowVersion         int64                  `json:"row_version"`           // 草稿的当前版本标识符。
	ActFileUuid        string                 `json:"act_file_uuid"`         // 验收证明书标识符。
	BundleID           string                 `json:"bundle_id"`             // 已验证商品清单的标识符。
	BundleSKUSummary   V1ArchiveSkuSummary    `json:"bundle_sku_summary"`
	CreatedDate        string                 `json:"created_date"` // 交货申请创建日期和时间。
}

type V1FbpDraftDirectDeleteResponse struct {
	CancellationState V1CancellationState `json:"cancellation_state"`
	RowVersion        int64               `json:"row_version"` // 草稿的当前版本标识符。
}

type V1FbpDraftDirectProductValidateResponseRejectedItem struct {
	SKU              int64               `json:"sku"`               // 商品标识符（SKU）。
	Volume           float64             `json:"volume"`            // 商品体积。
	Barcode          string              `json:"barcode"`           // 条形码。
	IconName         string              `json:"icon_name"`         // 商品图片链接。
	Name             string              `json:"name"`              // 商品名称。
	OfferID          string              `json:"offer_id"`          // 卖家系统中的商品货号。
	Quantity         int32               `json:"quantity"`          // 商品数量。
	RejectionReasons []V1BundleItemError `json:"rejection_reasons"` // 拒绝原因： - `BUNDLE_ITEM_ERROR_UNSPECIFIED`——未指定； - `OUT_OF_ASSORTMENT`——未找到商品； - `INVALID`——商品未创建； - `INCOMPATIBLE_WAREHOUS...
}

type V1FbpDraftDirectProductValidateResponseApprovedItem struct {
	Volume   float64 `json:"volume"`    // 商品体积。
	Barcode  string  `json:"barcode"`   // 条形码。
	IconName string  `json:"icon_name"` // 商品图片链接。
	Name     string  `json:"name"`      // 商品名称。
	OfferID  string  `json:"offer_id"`  // 卖家系统中的商品货号。
	Quantity int32   `json:"quantity"`  // 商品数量。
	SKU      int64   `json:"sku"`       // 商品标识符（SKU）。
}

type V1FbpDraftDirectProductValidateResponse struct {
	BundleGenerated bool                                                  `json:"bundle_generated"` // `true`，前提是已创建校验商品列表。
	BundleID        string                                                `json:"bundle_id"`        // 校验商品列表标识符。
	RejectedItems   []V1FbpDraftDirectProductValidateResponseRejectedItem `json:"rejected_items"`   // 被拒绝的商品。
	ApprovedItems   []V1FbpDraftDirectProductValidateResponseApprovedItem `json:"approved_items"`   // 已确认商品。
}

type V1FbpDraftDirectRegistrateRequest struct {
	SupplyID   string `json:"supply_id"`   // 交货标识符。
	RowVersion int64  `json:"row_version"` // 草稿的当前版本标识符。
}

// 排序参数： - `SKU`——SKU； - `NAME`——按商品名称； - `QUANTITY`——按数量； - `TOTAL_VOLUME_IN_LITRES`——按体积（升）。
type V1ItemSortField string

const (
	V1ItemSortFieldSKU                 V1ItemSortField = "SKU"
	V1ItemSortFieldName                V1ItemSortField = "NAME"
	V1ItemSortFieldQuantity            V1ItemSortField = "QUANTITY"
	V1ItemSortFieldTotalVolumeINLitres V1ItemSortField = "TOTAL_VOLUME_IN_LITRES"
)

type V1FbpDraftDirectTplDlvCreateResponse struct {
	RowVersion int64  `json:"row_version"` // 草稿的当前版本标识符。
	SupplyID   string `json:"supply_id"`   // 交货标识符。
	DraftID    int64  `json:"draft_id"`    // 草稿标识符。
}

type V1FbpDraftDirectSellerDlvEditRequest struct {
	VehicleType   string `json:"vehicle_type"`   // 车辆类型。
	DriverName    string `json:"driver_name"`    // 司机姓名。
	RowVersion    int64  `json:"row_version"`    // 草稿的当前版本标识符。
	SupplyID      string `json:"supply_id"`      // 供货申请标识符。
	VehicleNumber string `json:"vehicle_number"` // 车牌号。
}

// 商品价格。
type MoneyPostingMoney struct {
	Amount   string `json:"amount"`   // 金额。
	Currency string `json:"currency"` // 货币单位。
}

// 计入Ozon折扣后的卖家价格。
type MoneyMoneySellerPrice struct {
	Currency string `json:"currency"` // 货币单位。
	Amount   string `json:"amount"`   // 金额。
}

type PostingV1PostingFbpListResponsePostingsProducts struct {
	CustomerPrice MoneyMoneyCustomerPrice `json:"customer_price"`
	Name          string                  `json:"name"`     // 订单中的商品名称。
	OfferID       string                  `json:"offer_id"` // 卖家系统中的商品标识符，即货号。
	Price         MoneyPostingMoney       `json:"price"`
	Quantity      int32                   `json:"quantity"` // 货件中的商品数量。
	SellerPrice   MoneyMoneySellerPrice   `json:"seller_price"`
	SKU           int64                   `json:"sku"` // Ozon系统中的商品标识符，即SKU。
}

type V1FbpDraftDirectCreateResponse struct {
	DraftID    int64  `json:"draft_id"`    // 草稿标识符。
	RowVersion int64  `json:"row_version"` // 草稿的当前版本标识符。
	SupplyID   string `json:"supply_id"`   // 交货标识符。
}

type FbpDraftDropOffPointListResponseDropOffPoint struct {
	City               string `json:"city"`                  // 城市。
	DropOffPointID     int64  `json:"drop_off_point_id"`     // 揽收点标识符。
	NearestDropOffDate string `json:"nearest_drop_off_date"` // 最近的发运日期。
	PointAddress       string `json:"point_address"`         // 接收点地址。
	ProvinceUuid       string `json:"province_uuid"`         // 省份唯一标识符。
}

type V1FbpDraftDirectRegistrateResponseRegistrationErrorBundleError struct {
	Errors []V1BundleItemError `json:"errors"` // 错误： - `BUNDLE_ITEM_ERROR_UNSPECIFIED`——未指定； - `OUT_OF_ASSORTMENT`——未找到商品； - `INVALID`——商品未创建； - `INCOMPATIBLE_WAREHOUSE`...
	SKU    int64               `json:"sku"`    // 商品标识符（SKU）。
}

// 错误。
type V1FbpDraftDirectRegistrateResponseRegistrationError struct {
	BundleErrors []V1FbpDraftDirectRegistrateResponseRegistrationErrorBundleError `json:"bundle_errors"` // 校验商品列表的错误。
	OrderError   V1OrderErrorType                                                 `json:"order_error"`
}

type V1FbpOrderDropOffCancelRequest struct {
	SupplyID string `json:"supply_id"` // 交货标识符。
}

type V1FbpDraftDropOffDeleteResponse struct {
	CancellationState V1CancellationState `json:"cancellation_state"`
	RowVersion        int64               `json:"row_version"` // 草稿的当前版本标识符。
}

// 配送详情。
type V1FbpDraftDirectSellerDlvCreateRequestDirectDetails struct {
	TimeslotStart string `json:"timeslot_start"` // 时间段开始时间。
	VehicleNumber string `json:"vehicle_number"` // 车牌号。
	VehicleType   string `json:"vehicle_type"`   // 车辆类型。
	DriverName    string `json:"driver_name"`    // 司机姓名。
}

type V1FbpDraftDirectSellerDlvCreateRequest struct {
	BundleID          string                                              `json:"bundle_id"` // 已验证商品清单的标识符。
	DeliveryDetails   V1FbpDraftDirectSellerDlvCreateRequestDirectDetails `json:"delivery_details"`
	PackageUnitsCount int32                                               `json:"package_units_count"` // 货位数量。
	WarehouseID       int64                                               `json:"warehouse_id"`        // 卖家仓库标识符。
}

type V1FbpDraftPickUpDeleteRequest struct {
	SupplyID string `json:"supply_id"` // 交货标识符。
}

type V1FbpAvailableTimeslotListResponse struct {
	Timeslots             []Fbpv1Timeslot                                          `json:"timeslots"`               // 可用时间段列表。
	WarehouseTimezoneName string                                                   `json:"warehouse_timezone_name"` // 卖家仓库的时区。
	Reasons               []V1FbpAvailableTimeslotListResponseEmptyTimeslotsReason `json:"reasons"`                 // 缺少时间段的原因： - `EMPTY_TIMESLOTS_REASON_UNSPECIFIED`——未定义； - `LOGISTICS_UNKNOWN`——物流方未知错误； - `NO_ROUTE`——没有路线； - `NO_ROUTE_S...
}

// 财务数据。
type PostingV1PostingFbpListResponsePostingsFinancialData struct {
	ClusterTo      string                                                         `json:"cluster_to"`      // 订单配送地区代码。
	DeliveryAmount float64                                                        `json:"delivery_amount"` // 配送费用。
	Products       []PostingV1PostingFbpListResponsePostingsFinancialDataProducts `json:"products"`        // 订单中的商品列表。
	ClusterFrom    string                                                         `json:"cluster_from"`    // 订单发出地区代码。
}

// Status values
type Status string

const (
	StatusAcceptanceInProgress Status = "acceptance_in_progress" // 接收中；
	StatusArbitration          Status = "arbitration"            // 仲裁；
	StatusAwaitingApprove      Status = "awaiting_approve"       // 等待确认；
	StatusAwaitingDeliver      Status = "awaiting_deliver"       // 等待发运；
	StatusAwaitingPackaging    Status = "awaiting_packaging"     // 等待包装；
	StatusAwaitingRegistration Status = "awaiting_registration"  // 等待登记；
	StatusCancelled            Status = "cancelled"              // 已取消；
	StatusClientArbitration    Status = "client_arbitration"     // 客户配送仲裁；
	StatusDelivered            Status = "delivered"              // 已配送；
	StatusDelivering           Status = "delivering"             // 运输中；
	StatusDriverPickup         Status = "driver_pickup"          // 司机正在送货；
	StatusNotAccepted          Status = "not_accepted"           // 在分拣中心尚未接收
)

type PostingV1PostingFbpListResponsePostings struct {
	FinancialData PostingV1PostingFbpListResponsePostingsFinancialData `json:"financial_data"`
	InProcessAt   string                                               `json:"in_process_at"`  // 货件开始处理的日期和时间。
	OrderID       int64                                                `json:"order_id"`       // 该货件所属订单的标识符。
	OrderNumber   string                                               `json:"order_number"`   // 该货件所属订单的编号。
	Status        string                                               `json:"status"`         // 货件状态： - `acceptance_in_progress`——接收中； - `arbitration`——仲裁； - `awaiting_approve`——等待确认； - `awaiting_deliver`——等待发运； - `a...
	OrderDate     string                                               `json:"order_date"`     // 订单的创建日期。
	PostingNumber string                                               `json:"posting_number"` // 货件编号。
	Products      []PostingV1PostingFbpListResponsePostingsProducts    `json:"products"`       // 货件中商品列表。
	ProviderID    int64                                                `json:"provider_id"`    // 配送服务标识符。
}

type PostingV1PostingFbpListResponse struct {
	Cursor   string                                    `json:"cursor"`   // 用于选择下一批数据的指针。
	Postings []PostingV1PostingFbpListResponsePostings `json:"postings"` // 货件列表。
}

type V1FbpDraftDropOffProvinceListRequest struct {
	WarehouseID int64 `json:"warehouse_id"` // 仓库标识符。
}

type V1FbpOrderDirectSellerDlvEditRequest struct {
	DriverName    string `json:"driver_name"`    // 司机姓名。
	RowVersion    int64  `json:"row_version"`    // 草稿的当前版本标识符。
	SupplyID      string `json:"supply_id"`      // 供货申请标识符。
	VehicleNumber string `json:"vehicle_number"` // 车牌号。
	VehicleType   string `json:"vehicle_type"`   // 车辆类型。
}

type V1FbpCreateActResponse struct {
	IsSuccess bool                                       `json:"is_success"` // `true`，前提是请求中没有错误。
	Errors    []FbpCreateActResponseCreateActErrorReason `json:"errors"`     // 错误原因： - `CREATE_ACT_ERROR_REASON_UNSPECIFIED` ——未定义； - `INVALID_ORDER_TYPE` ——无法为指定标识符创建验收证明书。
	FileUuid  string                                     `json:"file_uuid"`  // 验收证明书标识符。
}

// ErrorReasons values
type ErrorReasons string

const (
	ErrorReasonsReserveFailureTypeUnspecified ErrorReasons = "RESERVE_FAILURE_TYPE_UNSPECIFIED" // 未定义；
	ErrorReasonsRequestValidation             ErrorReasons = "REQUEST_VALIDATION"               // 请求中填写了过去的预定日期；
	ErrorReasonsInvalidReserve                ErrorReasons = "INVALID_RESERVE"                  // 原始预留未找到、已失效或已包含申请，但尝试覆盖；
	ErrorReasonsLogisticsReason               ErrorReasons = "LOGISTICS_REASON"                 // 物流方错误；
	ErrorReasonsScheduleReason                ErrorReasons = "SCHEDULE_REASON"                  // 排期方错误；
	ErrorReasonsNOCapacity                    ErrorReasons = "NO_CAPACITY"                      // 无可用预定时段
)

type V1FbpDraftDirectTimeslotEditResponse struct {
	ErrorReasons []V1FbpDraftDirectTimeslotEditResponseReserveFailureType `json:"error_reasons"` // 错误原因： - `RESERVE_FAILURE_TYPE_UNSPECIFIED`——未定义； - `REQUEST_VALIDATION`——请求中填写了过去的预定日期； - `INVALID_RESERVE`——原始预留未找到、已失效...
	RowVersion   int64                                                    `json:"row_version"`   // 草稿的当前版本标识符。
}

type V1FbpDraftPickupCreateResponse struct {
	RowVersion int64  `json:"row_version"` // 草稿的当前版本标识符。
	SupplyID   string `json:"supply_id"`   // 交货标识符。
	DraftID    int64  `json:"draft_id"`    // 草稿标识符。
}

// 配送详细信息。
type V1FbpDraftDirectTplDlvCreateRequestDirectDetails struct {
	TrackingNumber       string `json:"tracking_number"`        // 货件跟踪号码。
	TransportCompanyName string `json:"transport_company_name"` // 物流公司名称。
	TimeslotStart        string `json:"timeslot_start"`         // 时间段开始本地时间。
}

type V1FbpEditTimeslotRequest struct {
	RowVersion    int64  `json:"row_version"`    // 草稿的当前版本标识符。
	SupplyID      string `json:"supply_id"`      // 供货申请标识符。
	TimeslotStart string `json:"timeslot_start"` // 时间段开始时间。
}

type V1FbpDraftGetRequest struct {
	SupplyID string `json:"supply_id"` // 交货标识符。
}

type V1FbpDraftDirectCreateRequest struct {
	BundleID          string                                     `json:"bundle_id"` // 已校验商品列表的标识符。要获取，请使用方法[/v1/fbp/draft/direct/product/validate](#operation/FbpDraftDirectProductValidate)。
	DeliveryDetails   V1FbpDraftDirectCreateRequestDirectDetails `json:"delivery_details"`
	PackageUnitsCount int32                                      `json:"package_units_count"` // 包装单位数量。
	WarehouseID       int64                                      `json:"warehouse_id"`        // 仓库标识符。
}

// 用于计算产品标签的仓库列表。
type GetSupplyOrderBundleRequestItemTagsCalculation struct {
	DropoffWarehouseID  string   `json:"dropoff_warehouse_id"`  // 用于发货的仓库标识符。
	StorageWarehouseIds []string `json:"storage_warehouse_ids"` // 发货仓库标识符列表，不超过 25 个值。
}

type V1GetSupplyOrderBundleRequest struct {
	BundleIds           []string                                       `json:"bundle_ids"` // 交货商品组成的标识符。可通过方法 [/v3/supply-order/get](#operation/SupplyOrderGet) 获取。
	IsAsc               bool                                           `json:"is_asc"`     // 传入 `true` 表示按升序排序。
	ItemTagsCalculation GetSupplyOrderBundleRequestItemTagsCalculation `json:"item_tags_calculation"`
	LastID              string                                         `json:"last_id"` // 当前页面中最后一个 SKU 值的标识符。
	Limit               int32                                          `json:"limit"`   // 每页商品数量。
	Query               string                                         `json:"query"`   // 搜索查询，例如按商品名称、货号或 SKU 搜索。
	SortField           V1ItemSortField                                `json:"sort_field"`
}

type V1FbpGetLabelRequest struct {
	Code     string `json:"code"`      // 标签生成任务标识符。
	SupplyID string `json:"supply_id"` // 交货标识符。
}

type V1FbpAvailableTimeslotListRequest struct {
	IntervalStart string `json:"interval_start"` // 可用时间段所需区间的开始日期。
	SupplyID      string `json:"supply_id"`      // 交货标识符。
	IntervalEnd   string `json:"interval_end"`   // 可用时间段所需区间的结束日期。
}

type V1FbpCreateLabelRequest struct {
	SupplyID string `json:"supply_id"` // 交货标识符。
}

type V1FbpCheckActStateRequest struct {
	FileUuid string `json:"file_uuid"` // 验收证明书标识符。
}

type V1FbpDraftListRequest struct {
	LastID int64 `json:"last_id"` // 页面上最后一个值的ID。运行第一个查询时，将此字段留空。 要检索以下数值，请从上一个查询的响应中指定`last_id`。
	Count  int32 `json:"count"`   // 响应中的商品数量。
}

type V1FbpCreateConsignmentNoteRequest struct {
	SupplyID string `json:"supply_id"` // 交货标识符。
}

type V1FbpDraftDirectTimeslotEditRequest struct {
	RowVersion    int64  `json:"row_version"`    // 草稿的当前版本标识符。
	SupplyID      string `json:"supply_id"`      // 供货申请标识符。
	TimeslotStart string `json:"timeslot_start"` // 时间段开始时间。
}

// 错误。
type V1FbpDraftPickUpRegistrateResponseRegistrationError struct {
	BundleErrors []V1FbpDraftPickUpRegistrateResponseRegistrationErrorBundleError `json:"bundle_errors"` // 商品验证列表错误。
	OrderError   V1OrderErrorType                                                 `json:"order_error"`
}

type V1FbpDraftPickUpRegistrateResponse struct {
	Error      V1FbpDraftPickUpRegistrateResponseRegistrationError `json:"error"`
	IsError    bool                                                `json:"is_error"`    // `true`，前提是有错误。
	RowVersion int64                                               `json:"row_version"` // 草稿的当前版本标识符。
}

type V1FbpDraftPickUpRegistrateRequest struct {
	RowVersion int64  `json:"row_version"` // 草稿的当前版本标识符。
	SupplyID   string `json:"supply_id"`   // 交货申请标识符。
}

type V1FbpEditTimeslotResponseReserveFailureType string

const (
	V1FbpEditTimeslotResponseReserveFailureTypeReserveFailureTypeUnspecified V1FbpEditTimeslotResponseReserveFailureType = "RESERVE_FAILURE_TYPE_UNSPECIFIED"
	V1FbpEditTimeslotResponseReserveFailureTypeRequestValidation             V1FbpEditTimeslotResponseReserveFailureType = "REQUEST_VALIDATION"
	V1FbpEditTimeslotResponseReserveFailureTypeInvalidReserve                V1FbpEditTimeslotResponseReserveFailureType = "INVALID_RESERVE"
	V1FbpEditTimeslotResponseReserveFailureTypeLogisticsReason               V1FbpEditTimeslotResponseReserveFailureType = "LOGISTICS_REASON"
	V1FbpEditTimeslotResponseReserveFailureTypeScheduleReason                V1FbpEditTimeslotResponseReserveFailureType = "SCHEDULE_REASON"
)

type V1FbpDraftDirectGetTimeslotRequest struct {
	BundleID      string `json:"bundle_id"`      // 已验证商品清单的标识符。
	IntervalEnd   string `json:"interval_end"`   // 可用时间段所需区间的结束日期。
	IntervalStart string `json:"interval_start"` // 可用时间段所需区间的开始日期。
	WarehouseID   int64  `json:"warehouse_id"`   // 卖家仓库标识符。
}

type V1FbpWarehouseListResponse struct {
	Warehouses []FbpWarehouseListResponseWarehouse `json:"warehouses"` // 仓库列表。
}

type V1FbpArchiveGetRequest struct {
	SupplyID string `json:"supply_id"` // 交货标识符。
}

type V1FbpArchiveListRequest struct {
	Count  string `json:"count"`   // 响应中的元素数量。
	LastID string `json:"last_id"` // 页面上最后一个值的标识符。首次请求时请留空。 如需获取后续数据，请填写上次响应中的 `last_id`。
}

type V1FbpDraftListResponseItem struct {
	CancellationState V1CancellationState  `json:"cancellation_state"`
	DeletedAt         string               `json:"deleted_at"`    // 草稿删除日期。
	Editable          bool                 `json:"editable"`      // `true`，如果草稿可以修改。
	IsCancelable      bool                 `json:"is_cancelable"` // `true`，如果草稿可以取消。
	Locked            bool                 `json:"locked"`        // `true`，如果草稿被封锁。
	Status            V1DraftStatus        `json:"status"`
	WarehouseID       int64                `json:"warehouse_id"` // 仓库标识符。
	CreatedAt         string               `json:"created_at"`   // 草稿创建日期。
	DeliveryDetails   V1fbpDeliveryDetails `json:"delivery_details"`
	ID                int64                `json:"id"`                  // 草稿标识符。
	IsDeletable       bool                 `json:"is_deletable"`        // `true`，如果草稿可以删除。
	PackageUnitsCount int32                `json:"package_units_count"` // 货位数量。
	SupplyID          string               `json:"supply_id"`           // 交货标识符。
	BundleID          string               `json:"bundle_id"`           // 验证后商品的列表标识符。
}

type V1FbpDraftListResponse struct {
	HasNext bool                         `json:"has_next"` // `true`，如果响应中没有返回所有值。
	Items   []V1FbpDraftListResponseItem `json:"items"`    // 草稿。
	LastID  int64                        `json:"last_id"`  // 页面上最后一个值的标识符。
}

type V1FbpDraftDirectTplDlvCreateRequest struct {
	PackageUnitsCount int32                                            `json:"package_units_count"` // 货位数量。
	WarehouseID       int64                                            `json:"warehouse_id"`        // 仓库标识符。
	BundleID          string                                           `json:"bundle_id"`           // 套装标识符。
	DeliveryDetails   V1FbpDraftDirectTplDlvCreateRequestDirectDetails `json:"delivery_details"`
}

type V1FbpDraftDirectProductValidateRequest struct {
	Skus        []V1FbpDraftDirectProductValidateRequestSkuItem `json:"skus"`         // 商品标识符（SKU）列表。
	WarehouseID int64                                           `json:"warehouse_id"` // 仓库标识符。
}

type V1FbpCreateLabelResponse struct {
	Code string `json:"code"` // 标签生成任务标识符。
}

type V1FbpDraftDirectRegistrateResponse struct {
	IsError    bool                                                `json:"is_error"`    // `true`，前提是有错误。
	RowVersion int64                                               `json:"row_version"` // 草稿的当前版本标识符。
	Error      V1FbpDraftDirectRegistrateResponseRegistrationError `json:"error"`
}

type V1FbpOrderPickUpDlvEditResponse struct {
	Error      V1OrderValidationError `json:"error"`
	IsError    bool                   `json:"is_error"`    // `true`，前提是有错误。
	RowVersion int64                  `json:"row_version"` // 草稿的当前版本标识符。
}

type V1FbpDraftDropOffRegistrateRequest struct {
	RowVersion int64  `json:"row_version"` // 草稿的当前版本标识符。
	SupplyID   string `json:"supply_id"`   // 交货申请标识符。
}

type V1FbpDraftDropOffPointTimetableRequest struct {
	DropOffPointID int64  `json:"drop_off_point_id"` // 揽收点标识符。
	ProvinceUuid   string `json:"province_uuid"`     // 省份唯一标识符。
	WarehouseID    int64  `json:"warehouse_id"`      // 仓库标识符。
}

type V1FbpDraftDropOffPointListResponse struct {
	DropOffPoints []FbpDraftDropOffPointListResponseDropOffPoint `json:"drop_off_points"` // 接收点列表。
}

type V1FbpOrderDropOffDlvEditRequest struct {
	DropOffDate string `json:"drop_off_date"` // 交货到揽收点的到达日期。
	RowVersion  int64  `json:"row_version"`   // 草稿的当前版本标识符。
	SupplyID    string `json:"supply_id"`     // 交货标识符。
}

type V1FbpCheckConsignmentNoteStateRequest struct {
	Code     string `json:"code"`      // 货物运单标识符。
	SupplyID string `json:"supply_id"` // 交货标识符。
}

type V1FbpCreateActRequest struct {
	SupplyID string `json:"supply_id"` // 交货标识符。
}

type V1FbpOrderDirectCancelResponse struct {
	IsError    bool                   `json:"is_error"`    // `true`，前提是有错误。
	RowVersion int64                  `json:"row_version"` // 草稿的当前版本标识符。
	Error      V1OrderValidationError `json:"error"`
}

// 标签生成任务状态： - `UNSPECIFIED`：未指定； - `IN_PROGRESS`：生成中； - `FINISHED`：生成成功； - `FAILED`：生成失败。
type FbpGetLabelResponseLabelCreationStateType string

const (
	FbpGetLabelResponseLabelCreationStateTypeUnspecified FbpGetLabelResponseLabelCreationStateType = "UNSPECIFIED"
	FbpGetLabelResponseLabelCreationStateTypeINProgress  FbpGetLabelResponseLabelCreationStateType = "IN_PROGRESS"
	FbpGetLabelResponseLabelCreationStateTypeFinished    FbpGetLabelResponseLabelCreationStateType = "FINISHED"
	FbpGetLabelResponseLabelCreationStateTypeFailed      FbpGetLabelResponseLabelCreationStateType = "FAILED"
)

type V1FbpGetLabelResponse struct {
	LabelURL string                                    `json:"label_url"` // 交货标签链接。
	State    FbpGetLabelResponseLabelCreationStateType `json:"state"`
}

type V1FbpEditTimeslotResponse struct {
	ErrorReasons []V1FbpEditTimeslotResponseReserveFailureType `json:"error_reasons"` // 错误原因： - `RESERVE_FAILURE_TYPE_UNSPECIFIED`——未定义； - `REQUEST_VALIDATION`——请求中填写了过去的预定日期； - `INVALID_RESERVE`——原始预留未找到、已失效...
	RowVersion   int64                                         `json:"row_version"`   // 草稿的当前版本标识符。
}

type V1FbpOrderDirectSellerDlvEditResponse struct {
	IsError    bool                   `json:"is_error"`    // `true`，前提是有错误。
	RowVersion int64                  `json:"row_version"` // 草稿的当前版本标识符。
	Error      V1OrderValidationError `json:"error"`
}

type V1FbpOrderGetRequest struct {
	SupplyID string `json:"supply_id"` // 交货标识符。
}

type V1FbpDraftDropOffPointListRequest struct {
	WarehouseID    int64  `json:"warehouse_id"`     // 仓库标识符。
	NextPageNumber int32  `json:"next_page_number"` // 下一页页码。
	PageSize       int32  `json:"page_size"`        // 每页包含的商品数量。
	ProvinceUuid   string `json:"province_uuid"`    // 省份唯一标识符。
}

type V1FbpDraftPickUpProductValidateRequest struct {
	WarehouseID int64                                           `json:"warehouse_id"` // 仓库标识符。
	Skus        []V1FbpDraftPickUpProductValidateRequestSkuItem `json:"skus"`         // 商品标识符（SKU）列表。
}

type V1FbpDraftDropOffDlvEditResponse struct {
	RowVersion int64 `json:"row_version"` // 草稿的当前版本标识符。
}

type FBPV1FbpOrderDirectTplDlvEditRequest struct {
	RowVersion           int64  `json:"row_version"`            // 草稿的当前版本标识符。
	SupplyID             string `json:"supply_id"`              // 交货申请标识符。
	TrackingNumber       string `json:"tracking_number"`        // 货件追踪号码。
	TransportCompanyName string `json:"transport_company_name"` // 物流公司名称。
}

type FBPV1FbpOrderDirectTplDlvEditResponse struct {
	Error      FBPV1OrderValidationError `json:"error"`
	IsError    bool                      `json:"is_error"`    // `true`，前提是有错误。
	RowVersion int64                     `json:"row_version"` // 草稿的当前版本标识符。
}

// 错误信息。
type FBPV1OrderValidationError struct {
	OrderErrors []FBPV1OrderValidationErrorErrorType `json:"order_errors"` // 错误类型： - `DELIVERY_DRIVER_NAME_LENGTH_MAXIMUM_REACHED`——司机姓名长度超出上限； - `DELIVERY_VEHICLE_GENRE_LENGTH_MAXIMUM_REACHED`——车辆...
}

type FBPV1OrderValidationErrorErrorType string

const (
	FBPV1OrderValidationErrorErrorTypeDeliveryDriverNameLengthMaximumReached               FBPV1OrderValidationErrorErrorType = "DELIVERY_DRIVER_NAME_LENGTH_MAXIMUM_REACHED"
	FBPV1OrderValidationErrorErrorTypeDeliveryVehicleGenreLengthMaximumReached             FBPV1OrderValidationErrorErrorType = "DELIVERY_VEHICLE_GENRE_LENGTH_MAXIMUM_REACHED"
	FBPV1OrderValidationErrorErrorTypeDeliveryVehicleRegistrationPlateLengthMaximumReached FBPV1OrderValidationErrorErrorType = "DELIVERY_VEHICLE_REGISTRATION_PLATE_LENGTH_MAXIMUM_REACHED"
	FBPV1OrderValidationErrorErrorTypeDeliveryTPLNameLengthMaximumReached                  FBPV1OrderValidationErrorErrorType = "DELIVERY_TPL_NAME_LENGTH_MAXIMUM_REACHED"
	FBPV1OrderValidationErrorErrorTypeDeliveryTrackingNumberLengthMaximumReached           FBPV1OrderValidationErrorErrorType = "DELIVERY_TRACKING_NUMBER_LENGTH_MAXIMUM_REACHED"
	FBPV1OrderValidationErrorErrorTypeDeliveryDriverNameEmpty                              FBPV1OrderValidationErrorErrorType = "DELIVERY_DRIVER_NAME_EMPTY"
	FBPV1OrderValidationErrorErrorTypeDeliveryVehicleGenreEmpty                            FBPV1OrderValidationErrorErrorType = "DELIVERY_VEHICLE_GENRE_EMPTY"
	FBPV1OrderValidationErrorErrorTypeDeliveryVehicleRegistrationPlateEmpty                FBPV1OrderValidationErrorErrorType = "DELIVERY_VEHICLE_REGISTRATION_PLATE_EMPTY"
	FBPV1OrderValidationErrorErrorTypeDeliveryTPLNameEmpty                                 FBPV1OrderValidationErrorErrorType = "DELIVERY_TPL_NAME_EMPTY"
	FBPV1OrderValidationErrorErrorTypeDeliveryTrackingNumberEmpty                          FBPV1OrderValidationErrorErrorType = "DELIVERY_TRACKING_NUMBER_EMPTY"
	FBPV1OrderValidationErrorErrorTypeDeliveryBYSellerEmpty                                FBPV1OrderValidationErrorErrorType = "DELIVERY_BY_SELLER_EMPTY"
	FBPV1OrderValidationErrorErrorTypeDeliveryBYTPLEmpty                                   FBPV1OrderValidationErrorErrorType = "DELIVERY_BY_TPL_EMPTY"
	FBPV1OrderValidationErrorErrorTypeReceiveDateNOTSET                                    FBPV1OrderValidationErrorErrorType = "RECEIVE_DATE_NOT_SET"
	FBPV1OrderValidationErrorErrorTypeSupplyTypeNOTSupported                               FBPV1OrderValidationErrorErrorType = "SUPPLY_TYPE_NOT_SUPPORTED"
	FBPV1OrderValidationErrorErrorTypeInvalidBusinessFlow                                  FBPV1OrderValidationErrorErrorType = "INVALID_BUSINESS_FLOW"
	FBPV1OrderValidationErrorErrorTypeOrderLocked                                          FBPV1OrderValidationErrorErrorType = "ORDER_LOCKED"
	FBPV1OrderValidationErrorErrorTypeInvalidTimeslot                                      FBPV1OrderValidationErrorErrorType = "INVALID_TIMESLOT"
	FBPV1OrderValidationErrorErrorTypeDropOFFDetailsEmpty                                  FBPV1OrderValidationErrorErrorType = "DROP_OFF_DETAILS_EMPTY"
	FBPV1OrderValidationErrorErrorTypePickUPAddressISEmpty                                 FBPV1OrderValidationErrorErrorType = "PICK_UP_ADDRESS_IS_EMPTY"
	FBPV1OrderValidationErrorErrorTypePickUPSenderNameISEmpty                              FBPV1OrderValidationErrorErrorType = "PICK_UP_SENDER_NAME_IS_EMPTY"
	FBPV1OrderValidationErrorErrorTypePickUPSenderPhoneISEmpty                             FBPV1OrderValidationErrorErrorType = "PICK_UP_SENDER_PHONE_IS_EMPTY"
	FBPV1OrderValidationErrorErrorTypePickUPAddressISTOOLarge                              FBPV1OrderValidationErrorErrorType = "PICK_UP_ADDRESS_IS_TOO_LARGE"
	FBPV1OrderValidationErrorErrorTypePickUPSenderNameISTOOLarge                           FBPV1OrderValidationErrorErrorType = "PICK_UP_SENDER_NAME_IS_TOO_LARGE"
	FBPV1OrderValidationErrorErrorTypePickUPSenderPhoneISTOOLarge                          FBPV1OrderValidationErrorErrorType = "PICK_UP_SENDER_PHONE_IS_TOO_LARGE"
	FBPV1OrderValidationErrorErrorTypePickUPCommentISTOOLarge                              FBPV1OrderValidationErrorErrorType = "PICK_UP_COMMENT_IS_TOO_LARGE"
	FBPV1OrderValidationErrorErrorTypePickUPDetailsEmpty                                   FBPV1OrderValidationErrorErrorType = "PICK_UP_DETAILS_EMPTY"
	FBPV1OrderValidationErrorErrorTypeDropOFFAddressNOTSET                                 FBPV1OrderValidationErrorErrorType = "DROP_OFF_ADDRESS_NOT_SET"
	FBPV1OrderValidationErrorErrorTypeInvalidDeclineReasonFORWarehouseType                 FBPV1OrderValidationErrorErrorType = "INVALID_DECLINE_REASON_FOR_WAREHOUSE_TYPE"
	FBPV1OrderValidationErrorErrorTypePickUPSenderPhoneHASNOTAllowedChars                  FBPV1OrderValidationErrorErrorType = "PICK_UP_SENDER_PHONE_HAS_NOT_ALLOWED_CHARS"
	FBPV1OrderValidationErrorErrorTypeTimeslotEmpty                                        FBPV1OrderValidationErrorErrorType = "TIMESLOT_EMPTY"
	FBPV1OrderValidationErrorErrorTypeTimeslotExpired                                      FBPV1OrderValidationErrorErrorType = "TIMESLOT_EXPIRED"
	FBPV1OrderValidationErrorErrorTypeBundleUpdateAlreadyINProgress                        FBPV1OrderValidationErrorErrorType = "BUNDLE_UPDATE_ALREADY_IN_PROGRESS"
	FBPV1OrderValidationErrorErrorTypeInvalidState                                         FBPV1OrderValidationErrorErrorType = "INVALID_STATE"
)

// 货件佣金。
type PostingV1PostingFbpListResponsePostingsFinancialDataProductsCommission struct {
	Amount  float64 `json:"amount"`  // 金额。
	Payout  float64 `json:"payout"`  // 付款。
	Percent float64 `json:"percent"` // 佣金比例。
}

// 退货佣金。
type PostingV1PostingFbpListResponsePostingsFinancialDataProductsReturnCommission struct {
	Amount  float64 `json:"amount"`  // 金额。
	Payout  float64 `json:"payout"`  // 付款。
	Percent float64 `json:"percent"` // 佣金比例。
}

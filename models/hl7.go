package models

import (
	"fmt"
	"strings"
)

type HL7StringType string

// 定义HL7 解析结构体
// 当前版本 hl7 v2

// 头消息段结构
// MSH|^~\&|C80||||20121113202904||ORU^R01|201211132029049055|P|2.6
type MSH struct {
	Codenc            HL7StringType `hl7:"0"`
	SendingApp        HL7StringType `hl7:"2"`
	SendingFacility   HL7StringType `hl7:"3"`
	ReceivingApp      HL7StringType `hl7:"4"`
	ReceivingFacility HL7StringType `hl7:"5"`
	MsgDate           HL7StringType `hl7:"6"`
	MessageType       HL7StringType `hl7:"8"`
	ControlID         HL7StringType `hl7:"9"`
	ProcessingID      HL7StringType `hl7:"10"`
	VersionID         HL7StringType `hl7:"11"`
	CharacterID       HL7StringType `hl7:"12"`
}

// 定义PID 段落消息
// PID|||987651234||zhang^san||1990-07-31|M
type PID struct {
	PatientID         HL7StringType `hl7:"2"`
	PatientIdentifier HL7StringType `hl7:"3"`
	PatientName       HL7StringType `hl7:"5"`
	DateOfBirth       HL7StringType `hl7:"7"`
	Sex               HL7StringType `hl7:"8"`
}

// PV1
// PV1||I|^^3-301&1
type Pv1 struct {
	ID                 HL7StringType `hl7:"1"` // 设置 ID，保留
	PatientCategory    HL7StringType `hl7:"2"` // 患者类别，一直是 I 住院患者
	PatientLocation    HL7StringType `hl7:"3"` // 患者位置 <>^<病房号>^<床号&网络床号>
	AdmissionType      HL7StringType `hl7:"4"` // 入院类型，N 表示新生儿，R 表示常规等
	PreAdmissionNumber HL7StringType `hl7:"5"` // 预输入院号码
	PreviousLocation   HL7StringType `hl7:"6"` // 患者之前位置
	AttendingDoctor    HL7StringType `hl7:"7"` // 接诊医生，保留
}

// OBR段消息结构
// OBR||||2^MON_SPOT_DATA^99COMEN|||20131213202904
type OBR struct {
	ID                  HL7StringType `hl7:"1"` // 设置 ID-OBR，设置 ID
	PlacerOrderNumber   HL7StringType `hl7:"2"` // 开单者医嘱号，保留
	FillerOrderNumber   HL7StringType `hl7:"3"` // 执行者医嘱号，保留
	UniversalServiceID  HL7StringType `hl7:"4"` // 通用服务标识，保留
	Priority            HL7StringType `hl7:"5"` // 优先等级，保留
	RequestDateTime     HL7StringType `hl7:"6"` // 请求日期时间，保留
	ObservationDateTime HL7StringType `hl7:"7"` // 观察日期时间，格式为 YYYYMMDDHHmmss
}

// MSA 消息段
// MSA|AA|201211132029049055。
type MSA struct {
	AcknowledgmentCode HL7StringType `hl7:"1"` // 确认代码：AA-接受、AE-出错、AR-拒绝
	MessageControlID   HL7StringType `hl7:"2"` // 消息控制 ID，对应 MSH-10 的消息控制 ID
	TextMessage        HL7StringType `hl7:"3"` // 文本信息：文本描述信息，正常时默认 NULL 或 ""
}

// OBX 段消息
// OBX||NM|52^||34.5||||||F
type OBX struct {
	ReferenceRange          HL7StringType `hl7:"7"`
	ID                      HL7StringType `hl7:"1"`
	ObservationIdentifier   HL7StringType `hl7:"3"`
	ObservationSubID        HL7StringType `hl7:"4"`
	ObservationValue        HL7StringType `hl7:"5"`
	Units                   HL7StringType `hl7:"6"`
	ValueType               HL7StringType `hl7:"2"`
	AbnormalFlags           HL7StringType `hl7:"8"`
	ObservationResultStatus HL7StringType `hl7:"11"` // F 表示最终结果 1
	NatureOfAbnormalTest    HL7StringType `hl7:"10"`
	ObservationDateTime     HL7StringType `hl7:"14"`
	DateOfLastNormalValue   HL7StringType `hl7:"12"`
	UserDefinedCheck        HL7StringType `hl7:"13"`
	Probability             HL7StringType `hl7:"9"`
}

type HL7Message struct {
	MSH MSH   `hl7:"MSH" json:"MSH"`
	PID PID   `hl7:"PID" json:"PID"`
	Pv1 Pv1   `hl7:"PV1" json:"PV1"`
	OBR OBR   `hl7:"OBR" json:"OBR"`
	MSA MSA   `hl7:"MSA" json:"MSA"`
	OBX []OBX `hl7:"OBX" json:"OBX"`
}

func (hl HL7StringType) GetSubField(subFieldIndex int) string {
	subFields := hl.GetSubFields()
	if subFieldIndex < len(subFields) {
		return subFields[subFieldIndex]
	}
	return ""
}

func (hl HL7StringType) GetSubFields() []string {
	subFields := strings.Split(string(hl), "^")
	return subFields
}

func (hl HL7StringType) String() string {
	return string(hl)
}


// hl7 ack 消息
func (hl HL7Message) NewAckInfo() string {
	msg := `MSH|^~\&|||||||ACK^|%s|%s|%s` + "\r" + `MSA|AA|%s||` + "\r"
	msg = fmt.Sprintf(msg, hl.MSH.ControlID, hl.MSH.ProcessingID, hl.MSH.VersionID, hl.MSH.ControlID)
	return msg
}

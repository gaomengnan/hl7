package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	bm "pkg/models"

	"gorm.io/gorm"
)

type (
	KMDimensions []KMDimension
	KMDimension  struct {
		Name   string `json:"name"`
		Value  string `json:"value"`
		Units  string `json:"units"`
		Status string `json:"status"`
		Range string `json:"range"`
	}
)

func (k *KMDimensions) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal JSONB value:", value))
	}
	err := json.Unmarshal(bytes, &k)
	if err != nil {
		return err
	}

	return nil
}

func (k KMDimensions) Value() (driver.Value, error) {
	jsoned, err := json.Marshal(k)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(jsoned).MarshalJSON()
}

// 科曼报告表
type KmcmsReport struct {
	ReportTime          bm.NULLTime    `gorm:"column:report_time"`
	UpdatedAt           time.Time    `gorm:"column:updated_at;default:CURRENT_TIMESTAMP;NOT NULL"`
	CreatedAt           time.Time    `gorm:"column:created_at;default:CURRENT_TIMESTAMP;NOT NULL"`
	PatientName         string       `gorm:"column:patient_name"`
	ReportNo            string       `gorm:"column:report_no;NOT NULL"`
	PatientIdentifyNo   string       `gorm:"column:patient_identify_no"`
	PatientID           string       `gorm:"column:patient_id"`
	VisitID             string       `gorm:"column:visit_id"`
	OutpatientServiceID string       `gorm:"column:outpatient_service_id"`
	ReportType          string       `gorm:"column:report_type"`
	ObservationTypeCode string       `gorm:"column:observation_type_code"`
	ReportName          string       `gorm:"column:report_name;NOT NULL"`
	ReportSource        string       `gorm:"column:report_source"`
	ReportDate          string       `gorm:"column:report_date;NOT NULL"`
	ReportDoctor        string       `gorm:"column:report_doctor"`
	Dimensions          KMDimensions `gorm:"column:dimensions"`
	ID                  int          `gorm:"column:id;primary_key;AUTO_INCREMENT"`
}

type KmModel struct {
	KmcmsReport
}

func NewKmModel() *KmModel {
	return &KmModel{}
}

func (m *KmModel) TableName() string {
	return "l_kmcms_report"
}

// GetByReportNo 根据报告单号获取报告
func (k *KmModel) GetByReportNo(db *gorm.DB, reportNo string) (KmcmsReport, error) {
	o := KmcmsReport{}
	err := db.Model(&KmModel{}).Where("report_no = ?", reportNo).Take(&o).Error
	if err != nil {
		return o, err
	}
	return o, nil
}

func (k *KmModel) Add(db *gorm.DB, data *KmcmsReport) error {
	return db.Table(k.TableName()).Create(&data).Error
}

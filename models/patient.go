package models

import (
	"database/sql"
	"pkg/core/database"
	"pkg/core/util/config"
	bmodel "pkg/models"
	"strings"

	"github.com/spf13/cast"
)

type PatientUserFromDB struct {
	PatientUserID           uint   `gorm:"column:patient_user_id;primaryKey;autoIncrement"`
	PatientName             string `gorm:"column:patient_name;size:50;not null"`
	PatientIdentifyNo       string `gorm:"column:patient_identify_no;size:50;not null;index:idx_patient_identify_no"`
	PatientIdentifyCardType uint8  `gorm:"column:patient_identify_card_type;default:1"` // 证件类型
	HisSource               *uint8 `gorm:"column:his_source"`                           // 可空
	HisPatientID            string `gorm:"column:his_patient_id;size:20;not null"`
	HisPatientNo            string `gorm:"column:his_patient_no;size:50;not null"`
}

type PatientQuery struct {
	Search            string `json:"Search" `     // 姓名/身份证号/门诊号/住院号
	PatientNo         string `json:"patient_no" ` // 腕带号
	Type              string `json:"Type"`        // 关键字类型
	ProjectId         string `json:"ProjectId"`   // 项目ID
	ProjectNo         string `json:"ProjectNo"`   // 项目编号
	HisPatientNo      string `json:"-"`
	PatientIdentifyNo string `json:"-"` // 身份证号
	PatientName       string `json:"-"` // 姓名
}

type (
	PatientEntities []*PatientEntity
	PatientEntity   struct {
		BIRTHDAY          bmodel.NullTime `db:"BIRTHDAY"`
		GCPCODE           sql.NullString  `db:"GCPCODE"`
		PROJECTNO         sql.NullString  `db:"PROJECTNO"`
		ISACTIVE          sql.NullString  `db:"ISACTIVE"`
		PATIENTNAME       sql.NullString  `db:"PATIENTNAME"`       // 受试者姓名
		PATIENTIDENTIFYNO sql.NullString  `db:"PATIENTIDENTIFYNO"` // 身份证号
		PHONE             sql.NullString  `db:"PHONE"`
		URGENTPHONE       sql.NullString  `db:"URGENTPHONE"`
		ADDRESS           sql.NullString  `db:"ADDRESS"`
		PROJECTSUBJECTID  sql.NullString  `db:"PROJECTSUBJECTID"`
		HISPATIENTNO      sql.NullString  `db:"HISPATIENTNO"`
		SEX               sql.NullString  `db:"SEX"`
		PROJECTID         sql.NullString  `db:"PROJECTID"`
		AGE               sql.NullString  `db:"AGE"`
	}
	PatientModel struct {
		PatientEntity
	}
)

func (m *PatientModel) TableName() string {
	tableName := "lchzxx"
	if config.OracleConfig.Schema != "" {
		tableName = config.OracleConfig.Schema + "." + tableName
	}
	return tableName
}

func (m *PatientModel) GetPatient(query PatientQuery) (resp PatientEntities, pager bmodel.Pagination, err error) {
	sqlStr := "SELECT * FROM " + m.TableName() + " WHERE 1=1"
	if query.Search != "" {
		sqlStr += "AND (TO_CHAR(patientname) like '%" + query.Search + "%' OR TO_CHAR(patientidentifyno) like '%" + query.Search + "%'  OR TO_CHAR(hispatientno) like '%" + query.Search + "%')"
	}

	if query.HisPatientNo != "" {
		sqlStr += ` AND TO_CHAR(hispatientno) = '` + query.HisPatientNo + "'"
	}

	if query.PatientNo != "" {
		sqlStr += ` AND TO_CHAR(hispatientno) = '` + query.PatientNo + "'"
	}

	if query.PatientName != "" {
		sqlStr += ` AND TO_CHAR(patientname) = '` + query.PatientName + "'"
	}

	if query.PatientIdentifyNo != "" {
		sqlStr += ` AND TO_CHAR(patientidentifyno) = '` + query.PatientIdentifyNo + "'"
	}
	// 获取数量

	counter, err := database.Oracle.Count(strings.Replace(sqlStr, "*", "COUNT(*)", 1))
	if err != nil {
		return
	}
	pager.Total = int64(counter)
	pager.Current = 1
	pager.PageSize = 10

	sqlStr += " AND ROWNUM <= " + cast.ToString(pager.PageSize)

	err = database.Oracle.QueryRows(&resp, sqlStr)
	return
}

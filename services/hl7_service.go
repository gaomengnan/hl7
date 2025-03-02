package services

import (
	"errors"
	"fmt"
	"net"
	"pkg/core/database"
	base_model "pkg/models"
	"strings"
	"time"

	"hl7/models"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

type HL7Service struct{}

func NewHL7Service() *HL7Service {
	ser := &HL7Service{}
	return ser
}

func (HL7Service) Locality(messages []*models.HL7Message) error {
	db := database.Mysql.GetDB()
	// ora := database.Oracle.GetDB()

	return db.Transaction(func(tx *gorm.DB) error {
		// master := base_model.NewHospitalReporMmasterModel(tx)
		// detail := base_model.NewHospitalReporDetailModel(tx)
		// logModelObj := base_model.NewHospitalReporOriginDataModel(tx)
		patientModel := models.PatientModel{}
		reportModel := models.NewKmModel()

		for _, item := range messages {
			// 报告单号使用消息ID
			controlId := item.MSH.ControlID
			obDateTime := item.OBR.ObservationDateTime

			reportNo := "KMCMS" + controlId.String()
			reportMatched, _ := reportModel.GetByReportNo(tx, reportNo)

			// 已经处理过当前消息
			if reportMatched.ID > 0 {
				return nil
			}

			// 如果没有观察日期不处理
			if obDateTime.String() == "" {
				return nil
			}

			parsedTime, err := time.ParseInLocation("20060102150405", obDateTime.String(), time.Local)
			if err != nil {
				return errors.New("ReportDateTime Error")
			}
			reportTime := parsedTime.Format("2006-01-02 15:04:05")
			reportDate := parsedTime.Format("2006-01-02")

			// if  {
			// 	reportTime = report.REPORTDATETIME.Time.Format("2006-01-02 15:04:05")
			// 	reportDate = report.REPORTDATETIME.Time.Format("2006-01-02")
			// }
			// name := item.PID.PatientName
			// fmt.Println(name)
			// fmt.Println(name.GetSubFields())
			patientId := item.PID.PatientIdentifier.String()

			if patientId == "" {
				return errors.New("PatientID Error")
			}
			patientRecords, _, err := patientModel.GetPatient(models.PatientQuery{
				HisPatientNo: patientId,
			})
			if err != nil {
				return err
			}

			if len(patientRecords) == 0 {
				return fmt.Errorf("PatientId [%s] Not Found In Database", patientId)
			}

			patientIdNo := patientRecords[0].PATIENTIDENTIFYNO.String

			masterReport := models.KmcmsReport{
				// IsSyncTracker:       1,
				ReportSource:      base_model.ReportSourceoutHospital,
				PatientName:       patientRecords[0].PATIENTNAME.String,
				PatientIdentifyNo: patientIdNo,
				PatientID:         patientId,
				ReportType:        "kmcms",
				ReportName:        "监护仪",
				ReportNo:          reportNo,
				ReportTime:        base_model.ToSQLNullTime(reportTime),
				ReportDate:        reportDate,
				ReportDoctor:      "",
			}

			// 指标数据
			var detailInputs models.KMDimensions
			for _, obx := range item.OBX {
				obId := obx.ObservationIdentifier
				identifierText := obId.GetSubField(1)
				sysVal := GetReferences().Find(identifierText)
				if sysVal != "" {
					identifierText = sysVal
				}

				ranges := obx.ReferenceRange.GetSubFields()
				di := models.KMDimension{
					// HospitalReportMasterId: masterReport.ID,
					Name:   identifierText,
					Value:  obx.ObservationValue.String(),
					Units:  obx.Units.GetSubField(1),
					Status: obx.AbnormalFlags.String(),
				}

				if len(ranges) > 0 {
					di.Range = strings.Join(ranges, "-")
				}
				detailInputs = append(detailInputs, di)
			}

			masterReport.Dimensions = detailInputs
			err = reportModel.Add(tx, &masterReport)
			if err != nil {
				// 如果是唯一索引重复了, 继续执行
				if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1062 {
					continue
				}
				return fmt.Errorf("创建reportMster失败: %s", err.Error())
			}

			// err = detail.ReportBatchStore(detailInputs)
			// if err != nil {
			// 	return fmt.Errorf("创建reportMsterDetail失败: %s", err.Error())
			// }

			// jsoned, _ := json.Marshal(messages)
			// err = logModelObj.ReportLogStore(base_model.HospitalReporOriginDataBaseModel{
			// 	HospitalReportMasterId: masterReport.ID, Data: string(jsoned),
			// })
			// if err != nil {
			// 	return fmt.Errorf("创建reportMsterDetail失败: %s", err.Error())
			// }

		}
		return nil
	})
}

func (HL7Service) ACK(msg string, conn net.Conn) (err error) {
	// 	msg := `MSH|^~\&||||||ACK^|%s|%s|%s\r
	// MSA|AA|%s||\r`
	// 发送 ACK 响应
	if !strings.HasSuffix(msg, "\r") {
		msg = msg + "\r"
	}
	_, err = conn.Write([]byte(msg))
	if err != nil {
		fmt.Println("Error sending ACK:", err)
		return
	}

	fmt.Printf("ACK sent: %#v", msg)
	return
}

package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Event struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Title        string             `bson:"title" json:"title"`
	Dept         string             `bson:"dept" json:"dept"`
	Type         string             `bson:"type" json:"type"`
	Date         string             `bson:"date" json:"date"`
	Desc         string             `bson:"desc" json:"desc"`
	Location     string             `bson:"location" json:"location"`
	StartTime    string             `bson:"startTime" json:"startTime"`
	EndTime      string             `bson:"endTime" json:"endTime"`
	DurationText string             `bson:"durationText" json:"durationText"`
	Link         string             `bson:"link" json:"link"`
	PDFURL       string             `bson:"pdfUrl" json:"pdfUrl"`

	// ✅ WORKFLOW
	Status        string `bson:"status" json:"status"` // HOD_PENDING / PRINCIPAL_PENDING / APPROVED / REJECTED
	ApprovalRoute string `bson:"approvalRoute" json:"approvalRoute"`

	CreatedBy string    `bson:"createdBy" json:"createdBy"`
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`

	// ✅ NEW (ADD THESE ONLY 👇)
	HodRemark       string    `bson:"hodRemark,omitempty" json:"hodRemark"`
	PrincipalRemark string    `bson:"principalRemark,omitempty" json:"principalRemark"`
	ReviewedBy      string    `bson:"reviewedBy,omitempty" json:"reviewedBy"`
	ReviewedAt      time.Time `bson:"reviewedAt,omitempty" json:"reviewedAt"`
}

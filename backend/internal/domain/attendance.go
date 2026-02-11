// Package domain contains the core business entities.
package domain

import (
	"time"
)

// AttendanceStatus represents the current working status.
type AttendanceStatus string

const (
	// StatusNotWorking indicates no active attendance record for today.
	StatusNotWorking AttendanceStatus = "NOT_WORKING"
	// StatusWorking indicates currently clocked in.
	StatusWorking AttendanceStatus = "WORKING"
	// StatusFinished indicates clocked out.
	StatusFinished AttendanceStatus = "FINISHED"
)

// Attendance represents a single work session (clock-in to clock-out).
type Attendance struct {
	ID         int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID     int64      `gorm:"column:user_id;not null;index:idx_attendances_user_id;index:idx_attendances_user_date" json:"user_id"`
	WorkDate   time.Time  `gorm:"column:work_date;type:date;not null;index:idx_attendances_user_date;index:idx_attendances_work_date" json:"work_date"`
	ClockInAt  time.Time  `gorm:"column:clock_in_at;not null" json:"clock_in_at"`
	ClockOutAt *time.Time `gorm:"column:clock_out_at" json:"clock_out_at,omitempty"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`

	// Associations
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName specifies the table name for Attendance.
func (Attendance) TableName() string {
	return "attendances"
}

// IsWorking checks if this attendance record is currently active (not clocked out).
func (a *Attendance) IsWorking() bool {
	return a.ClockOutAt == nil
}

// IsFinished checks if this attendance record is completed (clocked out).
func (a *Attendance) IsFinished() bool {
	return a.ClockOutAt != nil
}

// Duration calculates the work duration. Returns 0 if not clocked out yet.
func (a *Attendance) Duration() time.Duration {
	if a.ClockOutAt == nil {
		return 0
	}
	return a.ClockOutAt.Sub(a.ClockInAt)
}

// DurationSoFar calculates the work duration until now (for active records).
func (a *Attendance) DurationSoFar() time.Duration {
	if a.ClockOutAt != nil {
		return a.ClockOutAt.Sub(a.ClockInAt)
	}
	return time.Since(a.ClockInAt)
}

// TodayAttendance represents the current status for today's attendance.
type TodayAttendance struct {
	Status     AttendanceStatus `json:"status"`
	Attendance *Attendance      `json:"attendance,omitempty"`
}

// NewTodayAttendance creates a TodayAttendance based on today's records.
func NewTodayAttendance(attendances []Attendance) TodayAttendance {
	if len(attendances) == 0 {
		return TodayAttendance{Status: StatusNotWorking}
	}

	// Get the latest attendance record
	latest := attendances[0]
	for _, a := range attendances {
		if a.ID > latest.ID {
			latest = a
		}
	}

	if latest.IsWorking() {
		return TodayAttendance{
			Status:     StatusWorking,
			Attendance: &latest,
		}
	}

	return TodayAttendance{
		Status:     StatusFinished,
		Attendance: &latest,
	}
}

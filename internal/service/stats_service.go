package service

import (
	"onlineedu/internal/model"
)

type CourseReport struct {
	CourseID        string  `json:"course_id"`
	Title           string  `json:"title"`
	EnrollmentCount int     `json:"enrollment_count"`
	AvgRating       float64 `json:"avg_rating"`
	CompletionRate  float64 `json:"completion_rate"`
}

type InstructorReport struct {
	InstructorID    string  `json:"instructor_id"`
	Name            string  `json:"name"`
	CourseCount     int     `json:"course_count"`
	TotalEnrollment int     `json:"total_enrollment"`
	AvgRating       float64 `json:"avg_rating"`
}

type GlobalStats struct {
	StudentCount    int   `json:"student_count"`
	InstructorCount int   `json:"instructor_count"`
	CourseCount     int   `json:"course_count"`
	TotalEnrollment int   `json:"total_enrollment"`
	TotalRevenue    int64 `json:"total_revenue"`
}

type ExportSummary struct {
	Global      GlobalStats        `json:"global"`
	Courses     []CourseReport     `json:"courses"`
	Instructors []InstructorReport `json:"instructors"`
}

func (s *Service) CourseReports() []CourseReport {
	courses := s.store.ListCourses()
	reviews := s.store.ListReviews()
	reviewMap := make(map[string][]int, len(courses))
	for _, r := range reviews {
		reviewMap[r.CourseID] = append(reviewMap[r.CourseID], r.Rating)
	}
	reports := make([]CourseReport, 0, len(courses))
	for _, c := range courses {
		ens := s.store.ListEnrollmentsByCourse(c.ID)
		total := len(ens)
		completed := 0
		for _, e := range ens {
			if e.Status == model.EnrollmentStatusCompleted {
				completed++
			}
		}
		var rate float64
		if total > 0 {
			rate = float64(completed) / float64(total)
		}
		ratings := reviewMap[c.ID]
		var avg float64
		if len(ratings) > 0 {
			sum := 0
			for _, v := range ratings {
				sum += v
			}
			avg = float64(sum) / float64(len(ratings))
		}
		reports = append(reports, CourseReport{
			CourseID:        c.ID,
			Title:           c.Title,
			EnrollmentCount: total,
			AvgRating:       avg,
			CompletionRate:  rate,
		})
	}
	return reports
}

func (s *Service) InstructorReports() []InstructorReport {
	instructors := s.store.ListInstructors()
	courses := s.store.ListCourses()
	courseMap := make(map[string][]*model.Course)
	for _, c := range courses {
		courseMap[c.InstructorID] = append(courseMap[c.InstructorID], c)
	}
	reviews := s.store.ListReviews()
	reviewMap := make(map[string][]int)
	for _, r := range reviews {
		reviewMap[r.CourseID] = append(reviewMap[r.CourseID], r.Rating)
	}
	reports := make([]InstructorReport, 0, len(instructors))
	for _, ins := range instructors {
		insCourses := courseMap[ins.ID]
		totalEnroll := 0
		var allRatings []int
		for _, c := range insCourses {
			ens := s.store.ListEnrollmentsByCourse(c.ID)
			totalEnroll += len(ens)
			allRatings = append(allRatings, reviewMap[c.ID]...)
		}
		var avg float64
		if len(allRatings) > 0 {
			sum := 0
			for _, v := range allRatings {
				sum += v
			}
			avg = float64(sum) / float64(len(allRatings))
		}
		reports = append(reports, InstructorReport{
			InstructorID:    ins.ID,
			Name:            ins.Name,
			CourseCount:     len(insCourses),
			TotalEnrollment: totalEnroll,
			AvgRating:       avg,
		})
	}
	return reports
}

func (s *Service) GlobalStats() GlobalStats {
	students := s.store.ListStudents()
	instructors := s.store.ListInstructors()
	courses := s.store.ListCourses()
	enrollments := s.store.ListEnrollments()
	var revenue int64
	for _, e := range enrollments {
		if c, err := s.store.GetCourse(e.CourseID); err == nil {
			revenue += c.Price
		}
	}
	return GlobalStats{
		StudentCount:    len(students),
		InstructorCount: len(instructors),
		CourseCount:     len(courses),
		TotalEnrollment: len(enrollments),
		TotalRevenue:    revenue,
	}
}

func (s *Service) ExportSummary() ExportSummary {
	return ExportSummary{
		Global:      s.GlobalStats(),
		Courses:     s.CourseReports(),
		Instructors: s.InstructorReports(),
	}
}

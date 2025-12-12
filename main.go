package main

import(
	"net/http"
	"github.com/gin-gonic/gin"
	"errors"
)

type Student struct{
	ID	string  `json:"id"`
	Name string  `json:"name"`
	Major string  `json:"major"`
	Enrolled bool  `json:"bool"`
}

var students = []Student{
	{ID: "6502863", Name: "Asett", Major: "ICT", Enrolled: true},
	{ID: "6504264", Name: "Nann", Major: "IB", Enrolled: false},
	{ID: "6502865", Name: "Linn", Major: "ICT", Enrolled: true},
	{ID: "6502866", Name: "May", Major: "Civil", Enrolled: false},
	{ID: "6502867", Name: "Zean", Major: "Civil", Enrolled: false},
}

func getStudent(c *gin.Context){
	c.IndentedJSON(http.StatusOK, students)
}

func getStudentById(Id string) (*Student, error){
	for i, s := range students{
		if s.ID == Id {
			return &students[i], nil
		}
	}
	return nil, errors.New("Student Not Found")
}

func studentById(c *gin.Context){
	id := c.Param("id")
	student, err := getStudentById(id)
	if err != nil{
		c.IndentedJSON(http.StatusNotFound, gin.H{"message":"Student not found!"})
		return
	}
	c.IndentedJSON(http.StatusOK, student)
}

func addStudent(c *gin.Context){
	var newStudent Student

	if err := c.BindJSON(&newStudent); err != nil{
		return
	}
	students = append(students, newStudent)
	c.IndentedJSON(http.StatusCreated, newStudent)
}

func getStudentByQuery(c *gin.Context) (*Student, bool){
	id, ok := c.GetQuery("id")
	if !ok{
		return nil, false
	}
	student, error := getStudentById(id)
	if error != nil{
		return nil, false
	}
	return student, true
}

func enrollStudent(c *gin.Context){
	student, ok := getStudentByQuery(c)
	if !ok{
		return
	}
	if student.Enrolled == true{
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message":"Student is already enrolled"})
		return
	}
	student.Enrolled = true
	c.IndentedJSON(http.StatusOK, student)
}

func unenrollStudent(c *gin.Context){
	student, ok := getStudentByQuery(c)
	if !ok{
		return
	}
	if student.Enrolled == false{
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message":"Student is not enroll yet"})
		return
	}
	student.Enrolled = false
	c.IndentedJSON(http.StatusOK, student)
}

func deleteStudent(c *gin.Context){
	id := c.Param("id")
	student, error := getStudentById(id)
	if error != nil{
		c.IndentedJSON(http.StatusNotFound, gin.H{"message":"Student not Found"})
		return
	}
	index := -1
	for i, s := range students{
		if s.ID == student.ID{
			index = i
			break
		}
	}

	if index == -1 {
        c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Student not found"})
        return
    }

	students = append(students[:index],students[index+1:]...)
	c.IndentedJSON(http.StatusOK, gin.H{"message":"Student deleted successfully!"})

}

func main(){
	router := gin.Default()
	router.GET("/students", getStudent)
	router.GET("/students/:id", studentById)
	router.POST("/students", addStudent)
	router.PATCH("/enroll", enrollStudent)
	router.PATCH("/unenroll", unenrollStudent)
	router.DELETE("/delete/:id", deleteStudent)
	router.Run("localhost:8080")
}
/*
	 	# Adding a new task
		 task-cli add "Buy groceries"
		 # Output: Task added successfully (ID: 1)
		 # Updating and deleting tasks
		 task-cli update 1 "Buy groceries and cook dinner"
		 task-cli delete 1
		 # Marking a task as in progress or done
		 task-cli mark-in-progress 1
		 task-cli mark-done 1
		 # Listing all tasks
		 task-cli list
		 # Listing tasks by status
		 task-cli list done
		 task-cli list todo
		task-cli list in-progress
*/
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

type Status int

var id_counter int

const(
	// todo، in-progress، done
	in_todo Status =  iota
	in_progress
	done
)

var statusses = map[Status]string {
	in_todo : "todo",
	in_progress : "in_progress",
	done : "done",
}

func ErrorHandler(text string , err error) error {
	if err != nil{
		return fmt.Errorf("%v" , text)
	}
	return nil
}

type Todo struct{
	Id int
	Description string
	Status Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

var Mytodo []Todo

func Create(text string)(err error){
	todo := &Todo{
		Id : id_counter , 
		Description: text,
		Status: in_todo,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	Mytodo = append(Mytodo, *todo)
	
	id_counter++
	
	return err
}

func Update(id int , text string){

	file, _ := os.OpenFile(
		"todo.json",
		os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
		0644,
	)

	defer file.Close()
	
	err := json.NewDecoder(file).Decode(&Mytodo)

	ErrorHandler("error" , err)

	for i := range Mytodo{
		if Mytodo[i].Id == id{
			Mytodo[i].Description = text
			err := json.NewEncoder(file).Encode(&Mytodo)
			ErrorHandler("error",err)
			fmt.Println("Update sucssefully")
			return 
		}
	}	
}
	


func CreateJsonFile() {
    global_file, err := os.OpenFile("todo.json", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
    if err != nil {
        fmt.Println(err)
        return
    }
    defer global_file.Close()


    cttojson, err := json.Marshal(Mytodo)
    if err != nil {
        fmt.Println(err)
        return
    }

    _, err = global_file.Write(cttojson)
    if err != nil {
        fmt.Println(err)
    }
}

func UserInput() error{
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan(){
		input := strings.Fields(scanner.Text())

		if len(input) == 0 {
			continue
		}

		if input[0] != "task-cli"{
			return fmt.Errorf("prefix invalid! %v" , input[0])
		}

		switch input[1] {
			case "add":
				if len(input[1]) != 0 {
					err := Create(input[1])
					ErrorHandler("unsucssefully" , err)
				}
				fmt.Println("Sucssefully Created")
			case "update":
			
		}
		

		
	}
	
	return nil
}

func main(){
	
	Create("test")
	CreateJsonFile()


}

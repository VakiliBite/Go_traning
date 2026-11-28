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
	"strconv"
	"strings"
	"time"
	"slices"
)

type Status int

var id_counter int

func IdUpdater(){
	var get_last_id []int
	for i :=range Mytodo{
		get_last_id = append(get_last_id, Mytodo[i].Id)
	}
	id_counter = slices.Max(get_last_id) + 1
}

const(
	// todo، in-progress، done
	in_todo Status =  iota
	in_progress
	done
)

var statusses = map[Status]string {
	in_todo : "todo",
	in_progress : "in-progress",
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
	SaveFile()
	id_counter++
	
	return err
}

func Read() []Todo{
	LoadFile()
	return Mytodo
}

func Update(id int , text string){
	LoadFile()
	for i := range Mytodo{
		if Mytodo[i].Id == id{
			Mytodo[i].Description = text
			defer SaveFile()
			// ErrorHandler("error",err)
			fmt.Println("Update sucssefully")
			return 
		}
	}	
}

func Delete(id int){
	LoadFile()
	defer SaveFile()
	for i := range Mytodo{
		if Mytodo[i].Id == id{
			Mytodo = append(Mytodo[:i], Mytodo[i+1:]... )
		}
	}	
}
	
func LoadFile() error{
	global_file, err := os.Open("todo.json")
 	if err != nil {
	        return fmt.Errorf("%v" , err)
    }
	defer global_file.Close()

	return json.NewDecoder(global_file).Decode(&Mytodo)
}

func SaveFile() error{
 	global_file, err := os.OpenFile("todo.json", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
  	if err != nil {
   		return fmt.Errorf("%v" , err)
	}
	defer global_file.Close()

	return json.NewEncoder(global_file).Encode(Mytodo)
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
		switch  {
			
			case input[1]=="add":
				if len(input[1]) != 0 {
					err := Create(input[2])
					ErrorHandler("unsucssefully" , err)
				}
				fmt.Println("Sucssefully Created")
			case input[1]== "update":
				if len(input[2]) >= 0 {
					id , _ := strconv.Atoi(input[2])
					Update(id , input[3])
				}
				fmt.Println("Sucssefully Updated")
			case input[1]=="delete":
				if len(input[2])>= 0{
					id , _ := strconv.Atoi(input[2])
					Delete(id)
				}
				fmt.Println("Sucssefully Deleted")
			case input[1]=="list":
				if len(input) == 2 {
					fmt.Println(Read())
				}
				if len(input) == 3 {
					fmt.Println(ReadFilter(input[2]))
				}
			case strings.HasPrefix(input[1] , "mark-"):
				if len(input) == 3{
					id , _ := strconv.Atoi(input[2])
					status := strings.TrimPrefix(input[1] , "mark-")
					ChangeFilter(id , status)
				}
			case input[1]=="exit":
				return nil
		}
		

		
	}
	
	return nil
}

func ReadFilter(filter string) []Todo{
	var list_todos []Todo
	var save_key Status
	for key , value:= range statusses{
		if value == filter{
			save_key = key
		}
	}
	for i := range Mytodo{
		if Mytodo[i].Status == save_key{
			list_todos = append(list_todos, Mytodo[i])
		}
	}
	return list_todos
}

func ChangeFilter(id int , filter string){
	var save_key Status
	for key , value:= range statusses{
		if value == filter{
			save_key = key
		}
	}
	for i := range Mytodo{
		if Mytodo[i].Id == id{
			Mytodo[i].Status = save_key
			Mytodo[i].UpdatedAt = time.Now()
	
			fmt.Printf("%v task mark is changed!" , id)
		}
	}
	defer SaveFile()
	
}

func main(){
	LoadFile()
	IdUpdater()
	UserInput()
}
/*
 update , update func to better *
 create delete func *
 create readfile *

 better load and save file *

 create read with filter *
 create change todo mark *
 compelete user input *
 test project *
  get little update
 */
import React, { useState, useEffect } from 'react';

function App() {
  const [todos, setTodos] = useState([]);
  const [inputValue, setInputValue] = useState('');
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    fetchTodos();
  }, []);

  const fetchTodos = async () => {
    try {
      const response = await fetch('/api/todos');
      if (response.ok) {
        const data = await response.json();
        setTodos(data || []);
      }
    } catch (error) {
      console.error('Error fetching todos:', error);
    }
  };

  const addTodo = async () => {
    if (inputValue.trim() === '') return;
    
    setLoading(true);
    try {
      const response = await fetch('/api/todos', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ text: inputValue.trim() }),
      });
      
      if (response.ok) {
        const newTodo = await response.json();
        setTodos([...todos, newTodo]);
        setInputValue('');
      }
    } catch (error) {
      console.error('Error adding todo:', error);
    } finally {
      setLoading(false);
    }
  };

  const deleteTodo = async (id) => {
    try {
      const response = await fetch(`/api/todos/${id}`, {
        method: 'DELETE',
      });
      
      if (response.ok) {
        setTodos(todos.filter(todo => todo.id !== id));
      }
    } catch (error) {
      console.error('Error deleting todo:', error);
    }
  };

  const handleKeyPress = (e) => {
    if (e.key === 'Enter') {
      addTodo();
    }
  };

  return (
    <div className="container">
      <div className="todo-app">
        <h1 className="title">Todo リスト</h1>
        
        <div className="input-section">
          <input
            type="text"
            className="task-input"
            placeholder="新しいタスクを入力してください"
            value={inputValue}
            onChange={(e) => setInputValue(e.target.value)}
            onKeyPress={handleKeyPress}
          />
          <button 
            className="add-button" 
            onClick={addTodo}
            disabled={loading || inputValue.trim() === ''}
          >
            {loading ? '追加中...' : '追加'}
          </button>
        </div>

        <ul className="todo-list">
          {todos.length === 0 ? (
            <div className="empty-state">
              タスクがありません。新しいタスクを追加してください。
            </div>
          ) : (
            todos.map((todo) => (
              <li key={todo.id} className="todo-item">
                <span className="todo-text">{todo.text}</span>
                <button 
                  className="delete-button" 
                  onClick={() => deleteTodo(todo.id)}
                >
                  削除
                </button>
              </li>
            ))
          )}
        </ul>
      </div>
    </div>
  );
}

export default App;

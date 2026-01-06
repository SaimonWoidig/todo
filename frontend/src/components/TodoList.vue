<script setup lang="ts">
import type { Todo, CreateTodoRequest } from '@src/lib/api/gen';
import { completeTodo, createTodo, deleteTodo, incompleteTodo, listTodos, updateTodo } from '@src/lib/api/gen';
import TodoItem from './TodoItem.vue';
import { computed, onMounted, ref } from 'vue';

const todos = ref<Todo[]>([])
const loading = ref(false)
const meta = ref({ total: 0 })

const limit = ref(25)
const offset = ref(0)
const page = computed(() => Math.floor((offset.value / limit.value)) + 1)
const pageCount = computed(() => {
    if (meta.value.total === 0) return 0
    return Math.ceil(meta.value.total / limit.value)
}
)
const currentPageTotal = computed(() => limit.value < (meta.value.total-offset.value) ? limit.value * page.value : meta.value.total)
const canPrev = computed(() => offset.value > 0)
const canNext = computed(() => limit.value + offset.value < meta.value.total)
const changePage = (direction: number) => {
    offset.value = Math.max(0, offset.value + direction * limit.value) // clamp to 0
    fetchTodos()
}

const creating = ref(false)
const createdTodo = ref<CreateTodoRequest>({
    title: "",
    description: null
})

const fetchTodos = async () => {
    loading.value = true

    try {
        const response = await listTodos({
            query: {
                limit: limit.value,
                offset: offset.value
            }
        })
        if (response.error) {
            throw (response.error)
        }
        if (response.data.data === undefined) {
            throw ("response data is undefined")
        }

        todos.value = response.data.data

        if (response.data.meta === undefined) {
            throw ("response meta is undefined")
        }
        meta.value.total = response.data.meta.total
    } catch (error) {
        console.error("Failed to fetch todos:", error)
    } finally {
        loading.value = false
    }
}

const createTodoFn = async () => {
    if (!createdTodo.value.title.trim()) return

    creating.value = true
    try {
        const response = await createTodo({ body: createdTodo.value })
        if (response.error) {
            throw (response.error)
        }
        createdTodo.value = {
            title: "",
            description: null
        }
        await fetchTodos()
    } catch (error) {
        console.error(`failed to create todo:`, error)
    } finally {
        creating.value = false
    }
}

const handleComplete = async (id: string) => {
    try {
        const response = await completeTodo({
            path: {
                id: id
            }
        })
        if (response.error) {
            throw (response.error)
        }
        if (response.data.data === undefined) {
            throw ("response data is undefined")
        }
        const index = todos.value.findIndex(t => t.id === id)
        if (index !== -1) {
            todos.value[index] = response.data.data
        }
    } catch (error) {
        console.error(`failed to mark todo '${id}' as complete:`, error)
    }
}
const handleIncomplete = async (id: string) => {
    try {
        const response = await incompleteTodo({
            path: {
                id: id
            }
        })
        if (response.error) {
            throw (response.error)
        }
        if (response.data.data === undefined) {
            throw ("response data is undefined")
        }
        const index = todos.value.findIndex(t => t.id === id)
        if (index !== -1) {
            todos.value[index] = response.data.data
        }
    } catch (error) {
        console.error(`failed to mark todo '${id}' as incomplete:`, error)
    }
}
const handleUpdate = async (todo: Todo) => {
    try {
        const response = await updateTodo({
            path: {
                id: todo.id
            },
            body: {
                title: todo.title,
                description: todo.description,
                isDone: todo.isDone
            }
        })
        if (response.error) {
            throw (response.error)
        }
        if (response.data.data === undefined) {
            throw ("response data is undefined")
        }
        const index = todos.value.findIndex(t => t.id === todo.id)
        if (index !== -1) {
            todos.value[index] = response.data.data
        }
    } catch (error) {
        console.error(`failed to update todo '${todo.id}'`, error)
    }
}
const handleDelete = async (id: string) => {
    if (!confirm("Are you sure you want to delete this todo? This action is irreversible.")) return

    const wasLastOnPage = todos.value.length === 1

    try {
        const index = todos.value.findIndex(t => t.id === id)
        todos.value.splice(index, 1)
        meta.value.total -= 1

        const response = await deleteTodo({
            path: {
                id: id
            }
        })
        if (response.error) {
            throw (response.error)
        }

        if (wasLastOnPage) {
            changePage(-1)
        }
    } catch (error) {
        console.error(`failed to delete todo '${id}':`, error)
        await fetchTodos()
    }
}

onMounted(() => {
    fetchTodos()
})
</script>

<template>
    <div class="todo-list-app">
        <div class="create-form">
            <h2>New todo</h2>
            <form @submit.prevent="createTodoFn">
                <input v-model="createdTodo.title" required placeholder="Todo title" class="input-title" /><br />
                <textarea v-model="createdTodo.description" class="input-description" rows="2"
                    placeholder="Description of todo ... (optional)"></textarea><br />
                <button type="submit" class="btn btn-primary" :disabled="creating">
                    {{ creating ? "Creating..." : "Create todo" }}
                </button>
            </form>
        </div>

        <div class="todos-list">
            <h2>Todos</h2>
            <button @click="fetchTodos" class="btn btn-primary" :disabled="loading">Refresh</button>
            <div v-if="loading" class="loading">Loading...</div>
            <div v-else-if="todos.length === 0" class="empty-state">No todos yet. Create one!</div>
            <div v-else class="todo-grid">
                <div class="list-controls">
                    <button @click="changePage(-1)" class="btn btn-secondary pagination-prev"
                        :disabled="!canPrev">Prev</button>
                    <span class="page-info">{{ page }} of {{ pageCount }}</span>
                    <button @click="changePage(1)" class="btn btn-secondary pagination-next"
                        :disabled="!canNext">Next</button>
                </div>
                <small>(showing {{ currentPageTotal }} out of {{ meta.total }})</small>
                <TodoItem v-for="todo in todos" :key="todo.id" :todo="todo" @complete="handleComplete"
                    @incomplete="handleIncomplete" @update="handleUpdate" @delete="handleDelete" />
            </div>
        </div>
    </div>
</template>

<style lang="css" scoped>
.todo-app {
    max-width: 800px;
    margin: 0 auto;
    padding: 2rem;
}

.create-form {
    background: #f8f9fa;
    padding: 1.5rem;
    border-radius: 8px;
    margin-bottom: 2rem;
    border: 1px solid #e9ecef;
}

.form-row {
    display: flex;
    gap: 1rem;
    flex-direction: column;
}

.input-title {
    padding: 0.75rem;
    border: 1px solid #ddd;
    border-radius: 6px;
    font-size: 1rem;
}

.input-description {
    padding: 0.75rem;
    border: 1px solid #ddd;
    border-radius: 6px;
    font-size: 0.95rem;
    resize: vertical;
}

.todos-list {
    background: white;
    border-radius: 8px;
    overflow: hidden;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}

.list-controls {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1.5rem;
    background: #f8f9fa;
    border-bottom: 1px solid #e9ecef;
}

.stats {
    font-weight: 500;
    color: #495057;
}

.pagination-controls {
    display: flex;
    gap: 0.5rem;
    align-items: center;
}

.page-info {
    font-weight: 500;
    min-width: 80px;
    text-align: center;
}

.btn {
    padding: 0.5rem 1rem;
    border: none;
    border-radius: 6px;
    cursor: pointer;
    font-size: 0.9rem;
    transition: all 0.2s;
}

.btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
}

.btn-primary {
    background: #007bff;
    color: white;
}

.btn-secondary {
    background: #6c757d;
    color: white;
}

.filter-select {
    padding: 0.4rem 0.75rem;
    border: 1px solid #ddd;
    border-radius: 6px;
    background: white;
}

.loading,
.empty-state {
    padding: 3rem;
    text-align: center;
    color: #6c757d;
}

.todos-grid {
    max-height: 600px;
    overflow-y: auto;
}

@media (max-width: 768px) {
    .list-controls {
        flex-direction: column;
        gap: 1rem;
        align-items: stretch;
    }

    .pagination-controls {
        justify-content: center;
    }
}
</style>
<script setup lang="ts">
import type { Todo } from '@src/lib/api/gen';
import { computed, ref } from 'vue';
interface Props {
    todo: Todo
}

const props = defineProps<Props>()

const emit = defineEmits<{
    complete: [id: string]
    incomplete: [id: string]
    update: [todo: Todo]
    delete: [id: string]
}>()

const editing = ref(false)
const editedTodo = ref<Todo>({ ...props.todo })

const checkboxModel = computed({
  get: () => props.todo.isDone,
  set: (value: boolean) => {
    if (value) {
      emit('complete', props.todo.id)
    } else {
      emit('incomplete', props.todo.id)
    }
  }
})

const saveEdit = () => {
    emit("update", editedTodo.value)
    editing.value = false
}
</script>

<template>
    <div class="todo-item" :class="{ 'completed': checkboxModel }">
        <input v-model="checkboxModel" type="checkbox" class="checkbox" />
        <div class="todo-content">
            <h3>{{ todo.title }}</h3>
            <p v-if="todo.description" class="description">{{ todo.description }}</p>
            <div class="meta">
                <small>Created: {{ todo.createdAt }}</small>
                <small v-if="todo.lastEditedAt !== todo.createdAt">Edited: {{ todo.lastEditedAt }}</small>
            </div>
        </div>
        <div class="todo-actions">
            <button @click="editing = !editing" class="btn btn-edit">{{ editing ? "Cancel" : "Edit" }}</button>
            <button @click="emit('delete', todo.id)" class="btn btn-danger">Delete</button>
        </div>
        <div v-if="editing" class="edit-form">
            <input v-model="editedTodo.title" required placeholder="New title" class="input-edit" />
            <textarea v-model="editedTodo.description" placeholder="New description" rows="2"
                class="input-edit"></textarea>
            <button @click="saveEdit" class="btn btn-primary btn-small">Save changes</button>
        </div>
    </div>
</template>

<style lang="css" scoped>
.todo-item {
    display: flex;
    align-items: flex-start;
    gap: 1rem;
    padding: 1.5rem;
    border-bottom: 1px solid #eee;
    transition: background 0.2s;
}

.todo-item:last-child {
    border-bottom: none;
}

.todo-item.completed {
    opacity: 0.7;
}

.todo-item.completed .todo-content h3 {
    text-decoration: line-through;
}

.checkbox {
    margin-top: 0.25rem;
    flex-shrink: 0;
}

.todo-content {
    flex: 1;
}

.todo-content h3 {
    margin: 0 0 0.5rem 0;
    font-size: 1.1rem;
}

.description {
    margin: 0 0 0.75rem 0;
    color: #666;
}

.meta {
    display: flex;
    gap: 1rem;
    font-size: 0.85rem;
    color: #999;
}

.todo-actions {
    display: flex;
    gap: 0.5rem;
    flex-shrink: 0;
}

.btn {
    padding: 0.4rem 0.8rem;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    font-size: 0.85rem;
}

.btn-edit {
    background: #f8f9fa;
    color: #495057;
}

.btn-danger {
    background: #dc3545;
    color: white;
}

.btn-primary {
    background: #007bff;
    color: white;
}

.btn-small {
    padding: 0.3rem 0.6rem;
    font-size: 0.8rem;
}

.edit-form {
    margin-top: 1rem;
    padding-top: 1rem;
    border-top: 1px solid #eee;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
}

.input-edit {
    padding: 0.5rem;
    border: 1px solid #ddd;
    border-radius: 4px;
    font-size: 0.9rem;
}
</style>
import {
  createConnectQueryKey,
  useInfiniteQuery,
  useMutation,
} from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";
import { type SubmitEvent, useState } from "react";
import { Dialog } from "../../components/dialog";
import { EmployeeList } from "../../components/employee-list";
import { ErrorMessage } from "../../components/error-message";
import { EmployeeAdminService } from "../../gen/admin/v1/employee_admin_service_pb";

const { listEmployees, deleteEmployee } = EmployeeAdminService.method;

export function AdminPage() {
  const [deletingId, setDeletingId] = useState<string>();
  const query = useInfiniteQuery(
    listEmployees,
    { pageToken: "" },
    {
      pageParamKey: "pageToken",
      getNextPageParam: (lastPage) => lastPage.nextPageToken || undefined,
    },
  );

  return (
    <>
      <h1>Administration</h1>
      <EmployeeList
        query={query}
        actions={({ employeeId }) => (
          <button
            type="button"
            aria-label={`Delete ${employeeId}`}
            onClick={() => setDeletingId(employeeId)}
          >
            Delete
          </button>
        )}
      />
      {deletingId && (
        <DeleteDialog
          employeeId={deletingId}
          onClose={() => setDeletingId(undefined)}
        />
      )}
    </>
  );
}

function DeleteDialog({
  employeeId,
  onClose,
}: {
  employeeId: string;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const remove = useMutation(deleteEmployee, {
    onSuccess: () =>
      queryClient.invalidateQueries({
        queryKey: createConnectQueryKey({
          schema: listEmployees,
          cardinality: "infinite",
        }),
      }),
  });

  function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    const reason = String(new FormData(event.currentTarget).get("reason"));
    remove.mutate(
      { employeeId, reason: reason.trim() },
      { onSuccess: onClose },
    );
  }

  return (
    <Dialog title={`Delete ${employeeId}`} onClose={onClose}>
      <p>This permanently removes the record. You cannot undo it.</p>
      <form onSubmit={handleSubmit}>
        <label>
          Reason
          <input
            name="reason"
            required
            maxLength={200}
            pattern=".*\S.*"
            title="Must not be blank"
            aria-describedby="reason-hint"
          />
        </label>
        <p id="reason-hint">
          The reason goes to the audit log. Do not enter personal data.
        </p>
        <button type="submit" disabled={remove.isPending}>
          Delete permanently
        </button>
        <ErrorMessage error={remove.error} />
      </form>
    </Dialog>
  );
}

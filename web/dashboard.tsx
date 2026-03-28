"use client";

import React, { useState, useEffect } from 'react';
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select, SelectTrigger, SelectValue, SelectContent, SelectItem } from '@/components/ui/select';
import { Activity, Rocket, CheckCircle, XCircle, Loader2 } from 'lucide-react';

const Dashboard = () => {
  const [jobs, setJobs] = useState([]);
  const [loading, setLoading] = useState(false);
  const [formData, setFormData] = useState({
    project_name: '',
    region: 'us-east-1',
    instance_size: 't3.micro'
  });

  const fetchJobs = async () => {
    try {
      const res = await fetch('http://localhost:8080/jobs');
      const data = await res.json();
      setJobs(data || []);
    } catch (err) {
      console.error("Failed to fetch jobs", err);
    }
  };

  useEffect(() => {
    fetchJobs();
    const interval = setInterval(fetchJobs, 5000);
    return () => clearInterval(interval);
  }, []);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setLoading(true);
    try {
      const res = await fetch('http://localhost:8080/provision', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(formData)
      });
      if (res.ok) {
        fetchJobs();
        setFormData({ project_name: '', region: 'us-east-1', instance_size: 't3.micro' });
      } else {
        const error = await res.json();
        alert(`Error: ${error.error}`);
      }
    } catch (err) {
      alert("Failed to submit job");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="p-8 max-w-6xl mx-auto space-y-8">
      <header className="flex justify-between items-center">
        <div>
          <h1 className="text-3xl font-bold tracking-tight text-slate-900">Aether</h1>
          <p className="text-slate-500">Self-Service Infrastructure Portal</p>
        </div>
        <Button variant="outline" onClick={fetchJobs}>
          <Activity className="mr-2 h-4 w-4" /> Refresh
        </Button>
      </header>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
        <Card className="md:col-span-1 border-slate-200">
          <CardHeader>
            <CardTitle className="text-lg flex items-center">
              <Rocket className="mr-2 h-5 w-5 text-blue-600" /> Provision New Stack
            </CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit} className="space-y-4">
              <div className="space-y-2">
                <label className="text-sm font-medium">Project Name</label>
                <Input 
                  placeholder="my-cool-app" 
                  value={formData.project_name}
                  onChange={(e) => setFormData({...formData, project_name: e.target.value})}
                  required
                />
              </div>
              <div className="space-y-2">
                <label className="text-sm font-medium">Region</label>
                <Select 
                  value={formData.region}
                  onValueChange={(val) => setFormData({...formData, region: val})}
                >
                  <SelectTrigger><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="us-east-1">US East (N. Virginia)</SelectItem>
                    <SelectItem value="us-west-2">US West (Oregon)</SelectItem>
                    <SelectItem value="eu-central-1">EU (Frankfurt)</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-2">
                <label className="text-sm font-medium">Instance Size</label>
                <Select 
                  value={formData.instance_size}
                  onValueChange={(val) => setFormData({...formData, instance_size: val})}
                >
                  <SelectTrigger><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="t3.micro">t3.micro</SelectItem>
                    <SelectItem value="t3.small">t3.small</SelectItem>
                    <SelectItem value="t3.medium">t3.medium</SelectItem>
                    <SelectItem value="t3.large">t3.large (Enterprise Only)</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <Button type="submit" className="w-full bg-blue-600 hover:bg-blue-700" disabled={loading}>
                {loading ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : "Deploy Stack"}
              </Button>
            </form>
          </CardContent>
        </Card>

        <Card className="md:col-span-2 border-slate-200">
          <CardHeader>
            <CardTitle className="text-lg">Status Monitor</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              {jobs.length === 0 ? (
                <div className="text-center py-12 text-slate-400">No deployments found</div>
              ) : (
                jobs.map((job) => (
                  <div key={job.id} className="p-4 rounded-lg border border-slate-100 bg-slate-50/50 flex flex-col space-y-2">
                    <div className="flex justify-between items-center">
                      <div>
                        <span className="font-semibold text-slate-900">{job.project_name}</span>
                        <span className="ml-2 text-xs text-slate-400 font-mono">{job.id.slice(0, 8)}</span>
                      </div>
                      <StatusBadge status={job.status} />
                    </div>
                    <div className="flex text-xs text-slate-500 space-x-4">
                      <span>{job.region}</span>
                      <span>{job.instance_size}</span>
                      <span>{new Date(job.created_at * 1000).toLocaleString()}</span>
                    </div>
                    {job.logs && (
                      <pre className="mt-2 p-2 bg-slate-900 text-slate-300 text-[10px] rounded overflow-x-auto">
                        {job.logs}
                      </pre>
                    )}
                  </div>
                ))
              )}
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
};

const StatusBadge = ({ status }) => {
  switch (status) {
    case 'PENDING':
      return <span className="flex items-center text-xs font-medium text-slate-500 bg-slate-100 px-2.5 py-0.5 rounded-full"><Loader2 className="mr-1 h-3 w-3 animate-spin" /> Pending</span>;
    case 'RUNNING':
      return <span className="flex items-center text-xs font-medium text-blue-600 bg-blue-50 px-2.5 py-0.5 rounded-full"><Loader2 className="mr-1 h-3 w-3 animate-spin" /> Provisioning</span>;
    case 'COMPLETED':
      return <span className="flex items-center text-xs font-medium text-emerald-600 bg-emerald-50 px-2.5 py-0.5 rounded-full"><CheckCircle className="mr-1 h-3 w-3" /> Deployed</span>;
    case 'FAILED':
      return <span className="flex items-center text-xs font-medium text-rose-600 bg-rose-50 px-2.5 py-0.5 rounded-full"><XCircle className="mr-1 h-3 w-3" /> Failed</span>;
    default:
      return null;
  }
};

export default Dashboard;
